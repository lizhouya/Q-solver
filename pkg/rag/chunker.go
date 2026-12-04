package rag

import (
	"fmt"
	"strings"
	"unicode"
)

const maxChunks = 50000

func chunkDocument(doc DocumentRecord, body string, limit int) []Chunk {
	var chunks []Chunk
	section := ""
	var text strings.Builder
	flush := func() {
		runes := []rune(strings.TrimSpace(text.String()))
		text.Reset()
		for start := 0; start < len(runes) && len(chunks) < limit; {
			end := min(start+550, len(runes))
			if end < len(runes) {
				for i := end - 1; i >= start+410; i-- {
					if strings.ContainsRune("\n。！？.!?；;", runes[i]) {
						end = i + 1
						break
					}
				}
			}
			value := strings.TrimSpace(string(runes[start:end]))
			if value != "" {
				i := len(chunks)
				chunks = append(chunks, Chunk{ID: fmt.Sprintf("%s-%d", doc.ID, i), DocID: doc.ID, SourcePath: doc.Path,
					SourceTitle: doc.Title, Section: section, ChunkIndex: i, Text: value, TokenCount: len(tokenize(value))})
			}
			if end == len(runes) {
				break
			}
			start = end - 90
			for i := start; i < start+30; i++ {
				if unicode.IsSpace(runes[i]) {
					start = i + 1
					break
				}
			}
		}
	}
	fence := ""
	var headings [3]string
	for body != "" && len(chunks) < limit {
		line, rest, _ := strings.Cut(body, "\n")
		body = rest
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			if fence == "" {
				fence = trimmed[:3]
			} else if strings.HasPrefix(trimmed, fence) {
				fence = ""
			}
		}
		heading, name, ok := strings.Cut(trimmed, " ")
		if fence == "" && ok && (heading == "#" || heading == "##" || heading == "###") {
			flush()
			level := len(heading) - 1
			headings[level] = strings.TrimSpace(name)
			clear(headings[level+1:])
			path := make([]string, 0, len(headings))
			for _, heading := range headings {
				if heading != "" {
					path = append(path, heading)
				}
			}
			section = strings.Join(path, " / ")
		}
		text.WriteString(line)
		text.WriteByte('\n')
	}
	flush()
	return chunks
}
