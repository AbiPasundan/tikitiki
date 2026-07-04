package content

import (
	"fmt"
	"strings"
)

// LanguageInfo describes a supported typing language or programming language.
type LanguageInfo struct {
	Code   string
	Name   string
	IsCode bool
}

// SupportedLanguages lists all supported languages in display order.
var SupportedLanguages = []LanguageInfo{
	{Code: "en", Name: "English", IsCode: false},
	{Code: "id", Name: "Indonesia", IsCode: false},
	{Code: "go", Name: "Go", IsCode: true},
	{Code: "python", Name: "Python", IsCode: true},
	{Code: "js", Name: "JavaScript", IsCode: true},
}

// Options configures text generation for a typing session.
type Options struct {
	Language string
	Count    int // number of words for word-list languages
}

// Provider generates text for a typing test session.
type Provider interface {
	Generate(opts Options) (string, error)
}

// NormalizeLanguage maps aliases (e.g. "english", "py", "javascript") to canonical codes.
func NormalizeLanguage(lang string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(lang)) {
	case "en", "english", "eng":
		return "en", nil
	case "id", "indonesia", "indonesian", "ind":
		return "id", nil
	case "go", "golang":
		return "go", nil
	case "python", "py":
		return "python", nil
	case "js", "javascript":
		return "js", nil
	default:
		return "", fmt.Errorf("unsupported language %q (supported: en, id, go, python, js)", lang)
	}
}

// LanguageName returns the human-readable display name for a language code.
func LanguageName(lang string) string {
	norm, err := NormalizeLanguage(lang)
	if err != nil {
		return lang
	}
	for _, info := range SupportedLanguages {
		if info.Code == norm {
			return info.Name
		}
	}
	return norm
}

// IsCodeLanguage reports whether the language uses multi-line code snippets.
func IsCodeLanguage(lang string) bool {
	norm, err := NormalizeLanguage(lang)
	if err != nil {
		return false
	}
	for _, info := range SupportedLanguages {
		if info.Code == norm {
			return info.IsCode
		}
	}
	return false
}

// Generate creates typing text using the appropriate provider for opts.Language.
func Generate(opts Options) (string, error) {
	norm, err := NormalizeLanguage(opts.Language)
	if err != nil {
		return "", err
	}
	opts.Language = norm
	if IsCodeLanguage(norm) {
		return NewSnippetProvider().Generate(opts)
	}
	return NewWordProvider().Generate(opts)
}
