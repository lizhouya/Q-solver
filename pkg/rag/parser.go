package rag

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	maxDepth     = 8
	maxFileSize  = 64 << 20
	maxTextBytes = 32 << 20
	maxFiles     = 2000
	maxPDFPages  = 120
)

var errReadLimit = errors.New("文档内容超过读取上限")

var errScanSources = errors.New("部分知识库路径无法扫描")
var errFileLimit = errors.New("已达到最大文件数上限（2000 份），其余文件已跳过")

func parserFor(ext string) string {
	switch ext {
	case ".md":
		return "markdown"
	case ".txt":
		return "text"
	case ".json":
		return "json"
	case ".csv":
		return "csv"
	case ".docx":
		return "docx"
	case ".pdf":
		return "pdf_text"
	}
	return ""
}

func scanSources(ctx context.Context, sources []string) ([]DocumentRecord, error) {
	docs := make([]DocumentRecord, 0)
	seen := map[string]bool{}
	var walk func(string, int) error
	walk = func(path string, depth int) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		info, err := os.Lstat(path)
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 || isReparsePoint(info) {
			return nil
		}
		if info.IsDir() {
			if depth > maxDepth || ignoredDir(info.Name()) || isHiddenDirectory(info) {
				return nil
			}
			entries, err := os.ReadDir(path)
			if err != nil {
				return err
			}
			for _, entry := range entries {
				if err := walk(filepath.Join(path, entry.Name()), depth+1); err != nil && !errors.Is(err, os.ErrNotExist) {
					return err
				}
			}
			return nil
		}
		ext := strings.ToLower(filepath.Ext(path))
		parser := parserFor(ext)
		if !info.Mode().IsRegular() || parser == "" || seen[pathKey(path)] {
			return nil
		}
		if len(docs) == maxFiles {
			return errFileLimit
		}
		seen[pathKey(path)] = true
		doc := DocumentRecord{ID: hashString(path), Path: path, Ext: ext, Title: strings.TrimSuffix(info.Name(), filepath.Ext(path)),
			Size: info.Size(), ModTime: info.ModTime(), ParserUsed: parser}
		if info.Size() > maxFileSize {
			doc.Status = "skipped"
			doc.ErrorMsg = "文件超过 64 MiB 上限"
		}
		docs = append(docs, doc)
		return nil
	}
	var scanErr error
	for _, source := range sources {
		if err := checkSourcePath(filepath.Dir(source)); err != nil {
			scanErr = errScanSources
			continue
		}
		if err := walk(source, 0); err != nil {
			if errors.Is(err, errFileLimit) {
				return docs, errors.Join(scanErr, errFileLimit)
			}
			scanErr = errScanSources
		}
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return docs, scanErr
}

func ignoredDir(name string) bool {
	return strings.HasPrefix(name, ".") || strings.EqualFold(name, "node_modules") || strings.EqualFold(name, "__pycache__")
}

func boundedRead(r io.Reader, limit int64) ([]byte, error) {
	body, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err == nil && int64(len(body)) > limit {
		return nil, errReadLimit
	}
	return body, err
}

func readDocument(path string, limit int64) ([]byte, error) {
	if err := checkSourcePath(path); err != nil {
		return nil, err
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("来源不是普通文件")
	}
	return boundedRead(f, limit)
}

func checkSourcePath(path string) error {
	for current := path; ; current = filepath.Dir(current) {
		info, err := os.Lstat(current)
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 || isReparsePoint(info) {
			return errors.New("来源路径包含符号链接或目录联接")
		}
		if filepath.Dir(current) == current {
			return nil
		}
	}
}

func parseText(doc DocumentRecord, body []byte) (string, error) {
	if doc.Ext == ".docx" {
		return parseDOCX(body)
	}
	if len(body) > maxTextBytes {
		return "", errReadLimit
	}
	body = bytes.TrimPrefix(body, []byte{0xef, 0xbb, 0xbf})
	if !utf8.Valid(body) {
		return "", errors.New("文档不是有效的 UTF-8 文本")
	}
	switch doc.Ext {
	case ".json":
		return parseBoundedJSON(body, maxTextBytes)
	case ".csv":
		r := csv.NewReader(bytes.NewReader(body))
		r.FieldsPerRecord = -1
		var output strings.Builder
		for {
			fields, err := r.Read()
			if err == io.EOF {
				break
			}
			if err != nil {
				return "", err
			}
			output.WriteString(strings.Join(fields, " | "))
			output.WriteByte('\n')
			if output.Len() > maxTextBytes {
				return "", errReadLimit
			}
		}
		return output.String(), nil
	}
	return string(body), nil
}

func parseBoundedJSON(body []byte, limit int) (string, error) {
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	var output strings.Builder
	write := func(s string) error {
		if output.Len()+len(s) > limit {
			return errReadLimit
		}
		output.WriteString(s)
		return nil
	}
	type frame struct {
		isObj    bool
		expectK  bool
		hasItems bool
	}
	var stack []frame
	indentStr := func(depth int) string {
		if depth > 8 {
			depth = 8
		}
		return strings.Repeat("  ", depth)
	}
	tokens := 0
	topLevelValues := 0
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", err
		}
		tokens++
		if len(stack) == 0 {
			topLevelValues++
			if topLevelValues > 1 {
				return "", errors.New("JSON 文档包含多余内容")
			}
		}
		topIsObj := len(stack) > 0 && stack[len(stack)-1].isObj
		if d, ok := tok.(json.Delim); ok {
			switch d {
			case '{', '[':
				if len(stack) > 0 {
					top := &stack[len(stack)-1]
					if !top.isObj {
						if top.hasItems {
							if err := write("\n"); err != nil {
								return "", err
							}
						}
						if err := write(indentStr(len(stack))); err != nil {
							return "", err
						}
						top.hasItems = true
					} else {
						top.expectK = true
						top.hasItems = true
					}
				}
				if err := write(string(d) + "\n"); err != nil {
					return "", err
				}
				stack = append(stack, frame{isObj: d == '{', expectK: d == '{'})
			case '}', ']':
				if len(stack) > 0 {
					stack = stack[:len(stack)-1]
				}
				if err := write("\n" + indentStr(len(stack)) + string(d)); err != nil {
					return "", err
				}
			}
			continue
		}
		if topIsObj && stack[len(stack)-1].expectK {
			top := &stack[len(stack)-1]
			if top.hasItems {
				if err := write("\n"); err != nil {
					return "", err
				}
			}
			keyStr, _ := tok.(string)
			if err := write(indentStr(len(stack)) + strconv.Quote(keyStr) + ": "); err != nil {
				return "", err
			}
			top.expectK = false
			continue
		}
		if len(stack) > 0 {
			top := &stack[len(stack)-1]
			if !top.isObj {
				if top.hasItems {
					if err := write("\n"); err != nil {
						return "", err
					}
				}
				if err := write(indentStr(len(stack))); err != nil {
					return "", err
				}
				top.hasItems = true
			} else {
				top.expectK = true
				top.hasItems = true
			}
		}
		var val string
		switch v := tok.(type) {
		case string:
			val = strconv.Quote(v)
		case json.Number:
			val = v.String()
		case bool:
			if v {
				val = "true"
			} else {
				val = "false"
			}
		case nil:
			val = "null"
		default:
			val = fmt.Sprint(v)
		}
		if err := write(val); err != nil {
			return "", err
		}
	}
	if tokens == 0 || len(stack) != 0 || topLevelValues != 1 {
		return "", errors.New("JSON 文档不完整或格式无效")
	}
	return output.String(), nil
}

func effectiveRunes(text string) int {
	n := 0
	for _, r := range text {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			n++
		}
	}
	return n
}
