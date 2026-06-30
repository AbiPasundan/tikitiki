package config

import (
	"testing"
)

func TestDefaultAndCycleTheme(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.Theme != ThemeDefault {
		t.Fatalf("expected default theme %q, got %q", ThemeDefault, cfg.Theme)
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
