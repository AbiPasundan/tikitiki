package content

import (
	"strings"
	"testing"
)

func TestWordProviderGenerate(t *testing.T) {
	wp := NewWordProvider()

	for _, lang := range []string{"en", "id"} {
		text, err := wp.Generate(Options{Language: lang, Count: 30})
		if err != nil {
			t.Fatalf("Generate(%s) unexpected error: %v", lang, err)
		}
		words := strings.Fields(text)
		if len(words) != 30 {
			t.Fatalf("Generate(%s, 30) returned %d words, want 30", lang, len(words))
		}
	}

	if _, err := wp.Generate(Options{Language: "xx", Count: 10}); err == nil {
		t.Fatalf("expected error for unknown language")
	}
}

func TestSnippetProviderGenerateAndList(t *testing.T) {
	sp := NewSnippetProvider()

	for _, lang := range []string{"go", "python", "js"} {
		list, err := sp.List(lang)
		if err != nil {
			t.Fatalf("List(%s) error: %v", lang, err)
		}
		if len(list) < 5 {
			t.Fatalf("expected at least 5 snippets for %s, got %d", lang, len(list))
		}
		for i, s := range list {
			if !strings.Contains(s, "\n") {
				t.Fatalf("snippet %d for %s is not multi-line", i, lang)
			}
		}

		sample, err := sp.Generate(Options{Language: lang})
		if err != nil {
			t.Fatalf("Generate(%s) error: %v", lang, err)
		}
		if strings.TrimSpace(sample) == "" {
			t.Fatalf("empty snippet generated for %s", lang)
		}
	}

	if _, err := sp.Generate(Options{Language: "en"}); err == nil {
		t.Fatalf("expected error requesting snippet for word-list language")
	}
}

func TestNormalizeLanguageAndGenerate(t *testing.T) {
	cases := map[string]string{
		"English":    "en",
		"INDONESIA":  "id",
		"golang":     "go",
		"py":         "python",
		"JavaScript": "js",
	}
	for input, want := range cases {
		got, err := NormalizeLanguage(input)
		if err != nil {
			t.Fatalf("NormalizeLanguage(%q) error: %v", input, err)
		}
		if got != want {
			t.Fatalf("NormalizeLanguage(%q) = %q, want %q", input, got, want)
		}
		if _, err := Generate(Options{Language: input, Count: 10}); err != nil {
			t.Fatalf("Generate(%q) error: %v", input, err)
		}
	}
}
