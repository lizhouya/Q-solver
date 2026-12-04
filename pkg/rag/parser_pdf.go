package rag

import (
	"bytes"
	"compress/zlib"
	"encoding/hex"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf16"
)

var pdfStream = regexp.MustCompile(`(?s)(<<[^<>]*>>)[ \t\r\n]*stream(?:\r\n|\n|\r)`)
var pdfLength = regexp.MustCompile(`/Length\s+(\d+)\b(?:\s+(\d+)\s+R)?`)
var pdfPage = regexp.MustCompile(`/Type\s*/Page\b`)
var pdfFilter = regexp.MustCompile(`/Filter\s*(?:/FlateDecode\b|\[\s*/FlateDecode\s*\])`)
var pdfImage = regexp.MustCompile(`/Subtype\s*/Image\b`)

func extractPDF(body []byte) (string, bool, error) {
	if !bytes.HasPrefix(body, []byte("%PDF-")) {
		return "", false, errors.New("invalid PDF header")
	}
	var out strings.Builder
	remaining := int64(maxTextBytes)
	textStreams := 0
	for offset := 0; offset < len(body); {
		loc := pdfStream.FindSubmatchIndex(body[offset:])
		if loc == nil {
			break
		}
		dict := body[offset+loc[2] : offset+loc[3]]
		start := offset + loc[1]
		end := -1
		length := pdfLength.FindSubmatch(dict)
		if len(length) > 0 && len(length[2]) == 0 {
			n, err := strconv.Atoi(string(length[1]))
			if err == nil && n <= len(body)-start {
				after := bytes.TrimLeft(body[start+n:], "\r\n ")
				if bytes.HasPrefix(after, []byte("endstream")) {
					end = start + n
				}
			}
		}
		if end < 0 {
			n := bytes.Index(body[start:], []byte("endstream"))
			if n < 0 {
				break
			}
			end = start + n
		}
		offset = end + len("endstream")
		if pdfImage.Match(dict) {
			continue
		}
		stream := body[start:end]
		if bytes.Contains(dict, []byte("/Filter")) {
			if !pdfFilter.Match(dict) {
				continue
			}
			reader, err := zlib.NewReader(bytes.NewReader(stream))
			if err != nil {
				continue
			}
			stream, err = boundedRead(reader, remaining)
			reader.Close()
			if err != nil {
				return "", false, err
			}
		}
		remaining -= int64(len(stream))
		if remaining < 0 {
			return "", false, errReadLimit
		}
		value := pdfStreamText(stream)
		if effectiveRunes(value) >= 8 {
			textStreams++
		}
		if value != "" {
			out.WriteString(value)
			out.WriteByte('\n')
			if out.Len() > maxTextBytes {
				return "", false, errReadLimit
			}
		}
	}
	text := strings.TrimSpace(out.String())
	sparse := effectiveRunes(text) < 8 || textStreams < len(pdfPage.FindAllIndex(body, -1))
	return text, sparse, nil
}

type pdfToken struct {
	value string
	text  bool
}

func pdfStreamText(body []byte) string {
	var result strings.Builder
	var pending strings.Builder
	inText, array := false, false
	for i := 0; i < len(body); {
		token, next := nextPDFToken(body, i)
		i = next
		if token.text {
			if inText {
				pending.WriteString(token.value)
			}
			continue
		}
		switch token.value {
		case "BT":
			inText = true
		case "ET":
			inText = false
			pending.Reset()
			result.WriteByte('\n')
		case "[":
			array = true
			pending.Reset()
		case "]":
			array = false
		case "Tj", "TJ", "'", "\"":
			if inText && pending.Len() > 0 {
				result.WriteString(pending.String())
				result.WriteByte(' ')
			}
			pending.Reset()
		case "Td", "TD", "T*":
			if inText {
				result.WriteByte('\n')
			}
			pending.Reset()
		default:
			if array {
				if n, err := strconv.Atoi(token.value); err == nil && n < -120 {
					pending.WriteByte(' ')
				}
			}
		}
	}
	return strings.TrimSpace(result.String())
}

func nextPDFToken(body []byte, i int) (pdfToken, int) {
	c := body[i]
	if c <= 32 {
		return pdfToken{}, i + 1
	}
	if c == '%' {
		for i < len(body) && body[i] != '\r' && body[i] != '\n' {
			i++
		}
		return pdfToken{}, i
	}
	if c == '(' {
		var raw []byte
		depth := 1
		i++
		for i < len(body) && depth > 0 {
			c = body[i]
			i++
			switch c {
			case '\\':
				if i == len(body) {
					break
				}
				c = body[i]
				i++
				switch c {
				case 'n':
					c = '\n'
				case 'r':
					c = '\r'
				case 't':
					c = '\t'
				case 'b':
					c = '\b'
				case 'f':
					c = '\f'
				case '\n':
					continue
				case '\r':
					if i < len(body) && body[i] == '\n' {
						i++
					}
					continue
				default:
					if c >= '0' && c <= '7' {
						n := c - '0'
						for count := 1; count < 3 && i < len(body) && body[i] >= '0' && body[i] <= '7'; count++ {
							n = n*8 + body[i] - '0'
							i++
						}
						c = n
					}
				}
			case '(':
				depth++
			case ')':
				depth--
				if depth == 0 {
					continue
				}
			}
			raw = append(raw, c)
		}
		return pdfToken{pdfString(raw), true}, i
	}
	if c == '<' && i+1 < len(body) && body[i+1] != '<' {
		var encoded []byte
		i++
		for i < len(body) && body[i] != '>' {
			if body[i] > 32 {
				encoded = append(encoded, body[i])
			}
			i++
		}
		if len(encoded)%2 != 0 {
			encoded = append(encoded, '0')
		}
		decoded := make([]byte, hex.DecodedLen(len(encoded)))
		n, err := hex.Decode(decoded, encoded)
		if err != nil {
			return pdfToken{}, min(len(body), i+1)
		}
		return pdfToken{pdfString(decoded[:n]), true}, min(len(body), i+1)
	}
	start := i
	i++
	if !strings.ContainsRune("<>[]{}()'\"", rune(c)) {
		for i < len(body) && body[i] > 32 && !strings.ContainsRune("<>[]{}()'\"", rune(body[i])) {
			i++
		}
	}
	return pdfToken{value: string(body[start:i])}, i
}
func pdfString(raw []byte) string {
	if len(raw) >= 2 && raw[0] == 0xfe && raw[1] == 0xff {
		units := make([]uint16, 0, len(raw)/2)
		for i := 2; i+1 < len(raw); i += 2 {
			units = append(units, uint16(raw[i])<<8|uint16(raw[i+1]))
		}
		return string(utf16.Decode(units))
	}
	return strings.ToValidUTF8(string(raw), " ")
}
