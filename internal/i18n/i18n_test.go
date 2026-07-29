package i18n

import (
	"encoding/json"
	"testing"

	"github.com/AbiPasundan/tikitiki/assets"
)

func TestLocaleKeyParity(t *testing.T) {
	loadMap := func(path string) map[string]string {
		t.Helper()
		raw, err := assets.LocalesFS.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		var m map[string]string
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatalf("unmarshal %s: %v", path, err)
		}
		return m
	}

	en := loadMap("locales/en.json")
	id := loadMap("locales/id.json")

	if len(en) == 0 {
		t.Fatalf("en.json must not be empty")
	}
	for k, v := range en {
		if v == "" {
			t.Errorf("en.json has empty value for key %q", k)
		}
		if idVal, ok := id[k]; !ok {
			t.Errorf("id.json is missing key %q", k)
		} else if idVal == "" {
			t.Errorf("id.json has empty value for key %q", k)
		}
	}
	for k := range id {
		if _, ok := en[k]; !ok {
			t.Errorf("id.json has extra key %q not in en.json", k)
		}
	}
}

func TestTranslateAndFallback(t *testing.T) {
	t.Cleanup(func() { SetLanguage(LangEN) })

	SetLanguage(LangEN)
	if got := T("nav.settings"); got != "Settings" {
		t.Fatalf("expected English 'Settings', got %q", got)
	}
	if got := Tf("mode.words", map[string]any{"Count": 25}); got != "25 words" {
		t.Fatalf("expected '25 words', got %q", got)
	}

	SetLanguage(LangID)
	if got := T("nav.settings"); got != "Pengaturan" {
		t.Fatalf("expected Indonesian 'Pengaturan', got %q", got)
	}
	if got := Tf("mode.words", map[string]any{"Count": 25}); got != "25 kata" {
		t.Fatalf("expected '25 kata', got %q", got)
	}

	// Unsupported language falls back to English.
	SetLanguage("fr")
	if CurrentLanguage() != LangEN {
		t.Fatalf("expected fallback language %q, got %q", LangEN, CurrentLanguage())
	}
	if got := T("home.welcome"); got != "Welcome!" {
		t.Fatalf("expected fallback 'Welcome!', got %q", got)
	}

	// Missing key returns the key itself without panicking.
	if got := T("missing.key"); got != "missing.key" {
		t.Fatalf("expected missing key fallback, got %q", got)
	}
}

func TestNextLanguageCycle(t *testing.T) {
	if got := NextLanguage(LangEN, 1); got != LangID {
		t.Fatalf("expected %q, got %q", LangID, got)
	}
	if got := NextLanguage(LangID, 1); got != LangEN {
		t.Fatalf("expected wrap to %q, got %q", LangEN, got)
	}
	if got := NextLanguage(LangEN, -1); got != LangID {
		t.Fatalf("expected backward wrap to %q, got %q", LangID, got)
	}
}
