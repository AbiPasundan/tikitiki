package config

import (
	"os"
	"path/filepath"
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
