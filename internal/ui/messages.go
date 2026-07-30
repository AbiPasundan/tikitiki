package ui

import (
	"fmt"

	"github.com/AbiPasundan/tikitiki/internal/config"
	"github.com/AbiPasundan/tikitiki/internal/content"
	"github.com/AbiPasundan/tikitiki/internal/engine"
	"github.com/AbiPasundan/tikitiki/internal/i18n"
)

// TestConfig configures a single typing test run.
type TestConfig struct {
	Language   string
	Mode       string // "time", "words", or "snippet"
	TimeSec    int
	WordCount  int
	AutoIndent bool
}

// ModeLabel returns a short display label for the test mode (e.g. "30s", "25 words", "Snippet").
func (c TestConfig) ModeLabel() string {
	switch c.Mode {
	case "time":
		return fmt.Sprintf("%ds", c.TimeSec)
	case "words":
		return i18n.Tf("mode.words", map[string]any{"Count": c.WordCount})
	case "snippet":
		if c.TimeSec > 0 {
			return i18n.Tf("mode.snippet_timed", map[string]any{"Seconds": c.TimeSec})
		}
		return i18n.T("mode.snippet")
	default:
		return c.Mode
	}
}

// StorageMode returns the compact mode string stored in history.json (e.g. "30s", "25w", "snippet").
func (c TestConfig) StorageMode() string {
	switch c.Mode {
	case "time":
		return fmt.Sprintf("%ds", c.TimeSec)
	case "words":
		return fmt.Sprintf("%dw", c.WordCount)
	default:
		if c.TimeSec > 0 {
			return fmt.Sprintf("snippet-%ds", c.TimeSec)
		}
		return "snippet"
	}
}

// EffectiveConfig normalizes mode based on language (code languages default to snippet).
func (c TestConfig) EffectiveConfig() TestConfig {
	if norm, err := content.NormalizeLanguage(c.Language); err == nil {
		c.Language = norm
	}
	if content.IsCodeLanguage(c.Language) {
		c.Mode = "snippet"
	} else if c.Mode != "time" && c.Mode != "words" {
		c.Mode = "time"
	}
	if c.Mode == "time" && c.TimeSec <= 0 {
		c.TimeSec = 30
	}
	if c.Mode == "words" && c.WordCount <= 0 {
		c.WordCount = 25
	}
	return c
}

// StartTestMsg requests starting a new typing test.
type StartTestMsg struct {
	Config TestConfig
}

// RestartTestMsg requests restarting the current test with fresh content.
type RestartTestMsg struct{}

// BackToMenuMsg requests returning to the menu screen.
type BackToMenuMsg struct{}

// TestFinishedMsg signals that a typing test has ended.
type TestFinishedMsg struct {
	Config  TestConfig
	Metrics engine.Metrics
}

// ConfigUpdatedMsg notifies the root model when user settings changed.
type ConfigUpdatedMsg struct {
	Config config.Config
}
