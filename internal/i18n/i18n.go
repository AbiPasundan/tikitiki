package i18n

import (
	"encoding/json"
	"slices"
	"strings"
	"sync"

	"github.com/AbiPasundan/tikitiki/assets"
	goi18n "github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/language"
)

const (
	LangEN = "en"
	LangID = "id"
)

// SupportedLanguages lists all selectable UI languages in display order.
var SupportedLanguages = []string{LangEN, LangID}

var (
	bundle *goi18n.Bundle

	mu          sync.RWMutex
	currentLang = LangEN
	localizer   *goi18n.Localizer
)

func init() {
	bundle = goi18n.NewBundle(language.English)
	bundle.RegisterUnmarshalFunc("json", json.Unmarshal)
	_, _ = bundle.LoadMessageFileFS(assets.LocalesFS, "locales/en.json")
	_, _ = bundle.LoadMessageFileFS(assets.LocalesFS, "locales/id.json")
	localizer = goi18n.NewLocalizer(bundle, LangEN)
}

// Normalize maps UI language codes or aliases to a supported code, defaulting to "en".
func Normalize(lang string) string {
	switch strings.ToLower(strings.TrimSpace(lang)) {
	case "id", "indonesia", "indonesian":
		return LangID
	default:
		return LangEN
	}
}

// IsSupported reports whether lang is a canonical supported UI language code.
func IsSupported(lang string) bool {
	return slices.Contains(SupportedLanguages, lang)
}

// SetLanguage updates the active UI localizer, falling back to "en" if unsupported.
func SetLanguage(lang string) {
	norm := Normalize(lang)
	mu.Lock()
	defer mu.Unlock()
	currentLang = norm
	localizer = goi18n.NewLocalizer(bundle, norm, LangEN)
}

// CurrentLanguage returns the active UI language code.
func CurrentLanguage() string {
	mu.RLock()
	defer mu.RUnlock()
	return currentLang
}

// NextLanguage cycles through SupportedLanguages by delta (+1 or -1).
func NextLanguage(current string, delta int) string {
	norm := Normalize(current)
	n := len(SupportedLanguages)
	for i, code := range SupportedLanguages {
		if code == norm {
			return SupportedLanguages[(i+delta+n)%n]
		}
	}
	return LangEN
}

// LanguageLabel returns each language's native display name for the switcher.
func LanguageLabel(code string) string {
	switch Normalize(code) {
	case LangID:
		return "Indonesia"
	default:
		return "English"
	}
}

// T translates a static message ID, returning id if missing.
func T(id string) string {
	return Tf(id, nil)
}

// Tf translates a message ID with optional template data, returning id if missing.
func Tf(id string, data map[string]any) string {
	mu.RLock()
	loc := localizer
	mu.RUnlock()

	msg, err := loc.Localize(&goi18n.LocalizeConfig{
		MessageID:    id,
		TemplateData: data,
	})
	if err != nil {
		return id
	}
	return msg
}
