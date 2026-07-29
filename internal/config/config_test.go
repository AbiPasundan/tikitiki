package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultAndCycleTheme(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.Theme != ThemeDefault {
		t.Fatalf("expected default theme %q, got %q", ThemeDefault, cfg.Theme)
	}
	if cfg.UILang != "en" {
		t.Fatalf("expected default UILang %q, got %q", "en", cfg.UILang)
	}
	if !cfg.AutoIndent {
		t.Fatalf("expected AutoIndent to default to true")
	}

	next := NextTheme(ThemeDefault)
	if next != ThemeNord {
		t.Fatalf("expected next theme %q, got %q", ThemeNord, next)
	}
	wrap := NextTheme(ThemeLight)
	if wrap != ThemeDefault {
		t.Fatalf("expected wrap around to %q, got %q", ThemeDefault, wrap)
	}
}

func TestSaveAndLoadFrom(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")

	want := Config{
		Theme:        ThemeGruvbox,
		UILang:       "id",
		AutoIndent:   false,
		DefaultLang:  "go",
		DefaultMode:  "words",
		DefaultTime:  60,
		DefaultWords: 50,
	}
	if err := SaveTo(path, want); err != nil {
		t.Fatalf("SaveTo failed: %v", err)
	}

	got := LoadFrom(path)
	if got != want {
		t.Fatalf("loaded config %+v != want %+v", got, want)
	}
}

func TestLoadCorruptedFallsBackToDefault(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, []byte("{not valid json"), 0o644); err != nil {
		t.Fatalf("write corrupt file: %v", err)
	}

	got := LoadFrom(path)
	want := DefaultConfig()
	if got != want {
		t.Fatalf("expected default config on corrupt file, got %+v", got)
	}
}

func TestInvalidUILangFallsBackToEnglish(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, []byte(`{"ui_lang":"fr"}`), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}
	got := LoadFrom(path)
	if got.UILang != "en" {
		t.Fatalf("expected fallback UILang 'en', got %q", got.UILang)
	}
}
