package service

import "strings"

func ParseSensitiveWords(raw string) []string {
	replacer := strings.NewReplacer("，", ",", "；", "\n", ";", "\n", "\r\n", "\n", "\r", "\n", "\t", "\n")
	normalized := replacer.Replace(raw)

	parts := strings.FieldsFunc(normalized, func(r rune) bool {
		return r == '\n' || r == ','
	})

	words := make([]string, 0, len(parts))
	for _, part := range parts {
		word := strings.TrimSpace(part)
		if word == "" {
			continue
		}
		words = append(words, strings.ToLower(word))
	}

	return words
}

func FindSensitiveWord(content string, words []string) string {
	normalizedContent := strings.ToLower(strings.TrimSpace(content))
	if normalizedContent == "" || len(words) == 0 {
		return ""
	}

	for _, word := range words {
		normalizedWord := strings.TrimSpace(strings.ToLower(word))
		if normalizedWord == "" {
			continue
		}
		if strings.Contains(normalizedContent, normalizedWord) {
			return word
		}
	}

	return ""
}
