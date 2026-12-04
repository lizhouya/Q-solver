package rag

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"strings"
)

func parseDOCX(body []byte) (string, error) {
	archive, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		return "", err
	}
	for _, entry := range archive.File {
		if entry.Name != "word/document.xml" {
			continue
		}
		if entry.UncompressedSize64 > maxTextBytes {
			return "", errReadLimit
		}
		file, err := entry.Open()
		if err != nil {
			return "", err
		}
		defer file.Close()
		data, err := boundedRead(file, maxTextBytes)
		if err != nil {
			return "", err
		}
		decoder := xml.NewDecoder(bytes.NewReader(data))
		var out strings.Builder
		inText := false
		for {
			token, err := decoder.Token()
			if err == io.EOF {
				return out.String(), nil
			}
			if err != nil {
				return "", err
			}
			switch element := token.(type) {
			case xml.StartElement:
				switch element.Name.Local {
				case "t":
					inText = true
				case "tab":
					out.WriteByte('\t')
				case "br":
					out.WriteByte('\n')
				}
			case xml.CharData:
				if inText {
					out.Write(element)
				}
			case xml.EndElement:
				switch element.Name.Local {
				case "t":
					inText = false
				case "p", "tr":
					out.WriteByte('\n')
				case "tc":
					out.WriteByte('\t')
				}
			}
		}
	}
	return "", errors.New("DOCX document.xml is missing")
}
