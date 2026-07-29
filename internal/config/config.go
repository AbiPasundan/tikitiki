package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"

	"github.com/AbiPasundan/tikitiki/internal/i18n"
)

const appDirName = "typing-test"
const configFileName = "config.json"

// ThemeName identifies a visual color theme for the TUI.
type ThemeName string

const (
	ThemeDefault ThemeName = "default"
	ThemeNord    ThemeName = "nord"
	ThemeGruvbox ThemeName = "gruvbox"
	ThemeLight   ThemeName = "light"
)

// AvailableThemes lists all selectable UI themes in display order.
var AvailableThemes = []ThemeName{
	ThemeDefault,
	ThemeNord,
	ThemeGruvbox,
	ThemeLight,
}

// Config stores persistent user preferences for the typing test app.
type Config struct {
	Theme        ThemeName `json:"theme"`
	UILang       string    `json:"ui_lang"`
	AutoIndent   bool      `json:"auto_indent"`
	DefaultLang  string    `json:"default_lang"`
	DefaultMode  string    `json:"default_mode"`  // "time" or "words" (for words languages); snippets always use full snippet
	DefaultTime  int       `json:"default_time"`  // seconds: 15, 30, 60
	DefaultWords int       `json:"default_words"` // words: 10, 25, 50
}

// DefaultConfig returns sensible out-of-the-box settings.
func DefaultConfig() Config {
	return Config{
		Theme:        ThemeDefault,
		UILang:       i18n.LangEN,
		AutoIndent:   true,
		DefaultLang:  "en",
		DefaultMode:  "time",
		DefaultTime:  30,
		DefaultWords: 25,
	}
}

// Dir returns the application configuration directory path.
func Dir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, appDirName), nil
}

// Path returns the full path to config.json inside the app config directory.
func Path() (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, configFileName), nil
}

// Load reads config from the default path, falling back to DefaultConfig on
// missing or corrupted files so startup never fails.
func Load() Config {
	path, err := Path()
	if err != nil {
		return DefaultConfig()
	}
	return LoadFrom(path)
}

// LoadFrom reads config from a specific file path, returning DefaultConfig on error.
func LoadFrom(path string) Config {
	cfg := DefaultConfig()
	data, err := os.ReadFile(path)
	if err != nil {
		return cfg
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return DefaultConfig()
	}
	return sanitize(cfg)
}

func sanitize(cfg Config) Config {
	def := DefaultConfig()
	if !isValidTheme(cfg.Theme) {
		cfg.Theme = def.Theme
	}
	if !i18n.IsSupported(cfg.UILang) {
		cfg.UILang = i18n.Normalize(cfg.UILang)
	}
	if cfg.DefaultLang == "" {
		cfg.DefaultLang = def.DefaultLang
	}
	if cfg.DefaultMode != "time" && cfg.DefaultMode != "words" {
		cfg.DefaultMode = def.DefaultMode
	}
	if cfg.DefaultTime <= 0 {
		cfg.DefaultTime = def.DefaultTime
	}
	if cfg.DefaultWords <= 0 {
		cfg.DefaultWords = def.DefaultWords
	}
	return cfg
}

func isValidTheme(t ThemeName) bool {
	return slices.Contains(AvailableThemes, t)
}

// Save writes cfg to the default config.json path.
func Save(cfg Config) error {
	path, err := Path()
	if err != nil {
		return err
	}
	return SaveTo(path, cfg)
}

// SaveTo writes cfg as indented JSON to the specified path.
func SaveTo(path string, cfg Config) error {
	cfg = sanitize(cfg)
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func NextTheme(current ThemeName) ThemeName {
	for i, t := range AvailableThemes {
		if t == current {
			return AvailableThemes[(i+1)%len(AvailableThemes)]
		}
	}
	return ThemeDefault
}

// ErrInvalidConfig indicates an invalid config path or payload.
var ErrInvalidConfig = errors.New("invalid config")
