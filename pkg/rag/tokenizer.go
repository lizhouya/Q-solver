package rag

import (
	"strings"
	"unicode"
)

func cjk(r rune) bool {
	return unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul)
}

func tokenize(value string) []string {
	var tokens []string
	rs := []rune(value)
	for i := 0; i < len(rs); {
		if cjk(rs[i]) {
			tokens = append(tokens, string(rs[i]))
			if i+1 < len(rs) && cjk(rs[i+1]) {
				tokens = append(tokens, string(rs[i:i+2]))
			}
			i++
			continue
		}
		if !wordRune(rs[i]) {
			i++
			continue
		}
		start := i
		for i < len(rs) && wordRune(rs[i]) {
			i++
		}
		tokens = append(tokens, strings.ToLower(string(rs[start:i])))
		part := start
		for j := start; j <= i; j++ {
			if j == i || rs[j] == '_' || (j > part && unicode.IsUpper(rs[j]) &&
				(unicode.IsLower(rs[j-1]) || (j+1 < i && unicode.IsLower(rs[j+1])))) {
				if part < j && (part != start || j != i) {
					tokens = append(tokens, strings.ToLower(string(rs[part:j])))
				}
				part = j
				if j < i && rs[j] == '_' {
					part++
				}
			}
		}
	}
	return tokens
}
func wordRune(r rune) bool {
	return r == '_' || r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z'
}

func queryTokens(value string) []string {
	var tokens []string
	rs := []rune(value)
	original := []rune(value)
	for i, r := range original {
		if cjk(r) && ((i > 0 && cjk(original[i-1])) || (i+1 < len(rs) && cjk(rs[i+1]))) {
			if i+1 < len(rs) && cjk(rs[i+1]) {
				tokens = append(tokens, string(rs[i:i+2]))
			}
			rs[i] = ' '
		}
	}
	return append(tokens, tokenize(string(rs))...)
}
