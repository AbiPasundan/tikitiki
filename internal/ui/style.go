package ui

import (
	"github.com/AbiPasundan/tikitiki/internal/config"
	"github.com/charmbracelet/lipgloss"
)

// Palette defines colors for a UI theme.
type Palette struct {
	Primary  lipgloss.Color
	Accent   lipgloss.Color
	Text     lipgloss.Color
	Muted    lipgloss.Color
	Correct  lipgloss.Color
	Error    lipgloss.Color
	ErrorBg  lipgloss.Color
	CursorBg lipgloss.Color
	CursorFg lipgloss.Color
	Border   lipgloss.Color
	PanelBg  lipgloss.Color
	BadgeBg  lipgloss.Color
	BadgeFg  lipgloss.Color
}

// Styles holds pre-built lipgloss styles derived from a theme.
type Styles struct {
	ThemeName config.ThemeName
	Palette   Palette

	Frame         lipgloss.Style
	Sidebar       lipgloss.Style
	Content       lipgloss.Style
	Brand         lipgloss.Style
	NavActive     lipgloss.Style
	NavInactive   lipgloss.Style
	Title         lipgloss.Style
	Subtitle      lipgloss.Style
	Label         lipgloss.Style
	Value         lipgloss.Style
	AccentValue   lipgloss.Style
	Muted         lipgloss.Style
	Hint          lipgloss.Style
	Badge         lipgloss.Style
	BestBadge     lipgloss.Style
	OptionActive  lipgloss.Style
	OptionIdle    lipgloss.Style
	CharCorrect   lipgloss.Style
	CharIncorrect lipgloss.Style
	CharErrSpace  lipgloss.Style
	CharUntyped   lipgloss.Style
	CharCursor    lipgloss.Style
	StatBox       lipgloss.Style
	Divider       lipgloss.Style
}

func paletteFor(theme config.ThemeName) Palette {
	switch theme {
	case config.ThemeNord:
		return Palette{
			Primary:  lipgloss.Color("#88C0D0"),
			Accent:   lipgloss.Color("#EBCB8B"),
			Text:     lipgloss.Color("#ECEFF4"),
			Muted:    lipgloss.Color("#616E88"),
			Correct:  lipgloss.Color("#A3BE8C"),
			Error:    lipgloss.Color("#BF616A"),
			ErrorBg:  lipgloss.Color("#3B262B"),
			CursorBg: lipgloss.Color("#88C0D0"),
			CursorFg: lipgloss.Color("#2E3440"),
			Border:   lipgloss.Color("#4C566A"),
			PanelBg:  lipgloss.Color("#2E3440"),
			BadgeBg:  lipgloss.Color("#3B4252"),
			BadgeFg:  lipgloss.Color("#88C0D0"),
		}
	case config.ThemeGruvbox:
		return Palette{
			Primary:  lipgloss.Color("#FABD2F"),
			Accent:   lipgloss.Color("#FE8019"),
			Text:     lipgloss.Color("#EBDBB2"),
			Muted:    lipgloss.Color("#7C6F64"),
			Correct:  lipgloss.Color("#B8BB26"),
			Error:    lipgloss.Color("#FB4934"),
			ErrorBg:  lipgloss.Color("#3C201E"),
			CursorBg: lipgloss.Color("#FABD2F"),
			CursorFg: lipgloss.Color("#282828"),
			Border:   lipgloss.Color("#504945"),
			PanelBg:  lipgloss.Color("#282828"),
			BadgeBg:  lipgloss.Color("#3C3836"),
			BadgeFg:  lipgloss.Color("#FABD2F"),
		}
	case config.ThemeLight:
		return Palette{
			Primary:  lipgloss.Color("#2563EB"),
			Accent:   lipgloss.Color("#D97706"),
			Text:     lipgloss.Color("#1F2937"),
			Muted:    lipgloss.Color("#9CA3AF"),
			Correct:  lipgloss.Color("#15803D"),
			Error:    lipgloss.Color("#DC2626"),
			ErrorBg:  lipgloss.Color("#FEE2E2"),
			CursorBg: lipgloss.Color("#2563EB"),
			CursorFg: lipgloss.Color("#FFFFFF"),
			Border:   lipgloss.Color("#D1D5DB"),
			PanelBg:  lipgloss.Color("#F9FAFB"),
			BadgeBg:  lipgloss.Color("#DBEAFE"),
			BadgeFg:  lipgloss.Color("#1D4ED8"),
		}
	default:
		return Palette{
			Primary:  lipgloss.Color("#7AA2F7"),
			Accent:   lipgloss.Color("#E0AF68"),
			Text:     lipgloss.Color("#C0CAF5"),
			Muted:    lipgloss.Color("#565F89"),
			Correct:  lipgloss.Color("#9ECE6A"),
			Error:    lipgloss.Color("#F7768E"),
			ErrorBg:  lipgloss.Color("#3B2330"),
			CursorBg: lipgloss.Color("#7AA2F7"),
			CursorFg: lipgloss.Color("#1A1B26"),
			Border:   lipgloss.Color("#414868"),
			PanelBg:  lipgloss.Color("#1A1B26"),
			BadgeBg:  lipgloss.Color("#292E42"),
			BadgeFg:  lipgloss.Color("#7AA2F7"),
		}
	}
}

// NewStyles constructs lipgloss styles for the given theme name.
func NewStyles(theme config.ThemeName) Styles {
	p := paletteFor(theme)
	return Styles{
		ThemeName: theme,
		Palette:   p,
		Frame: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(p.Border),
		Sidebar: lipgloss.NewStyle().
			Padding(1, 2),
		Content: lipgloss.NewStyle().
			Padding(1, 3),
		Brand: lipgloss.NewStyle().
			Bold(true).
			Foreground(p.Primary),
		NavActive: lipgloss.NewStyle().
			Bold(true).
			Foreground(p.Accent),
		NavInactive: lipgloss.NewStyle().
			Foreground(p.Text),
		Title: lipgloss.NewStyle().
			Bold(true).
			Foreground(p.Text),
		Subtitle: lipgloss.NewStyle().
			Foreground(p.Primary).
			Bold(true),
		Label: lipgloss.NewStyle().
			Foreground(p.Muted).
			Width(16),
		Value: lipgloss.NewStyle().
			Foreground(p.Text).
			Bold(true),
		AccentValue: lipgloss.NewStyle().
			Foreground(p.Accent).
			Bold(true),
		Muted: lipgloss.NewStyle().
			Foreground(p.Muted),
		Hint: lipgloss.NewStyle().
			Foreground(p.Muted),
		Badge: lipgloss.NewStyle().
			Background(p.BadgeBg).
			Foreground(p.BadgeFg).
			Padding(0, 1).
			Bold(true),
		BestBadge: lipgloss.NewStyle().
			Background(p.Accent).
			Foreground(p.CursorFg).
			Padding(0, 1).
			Bold(true),
		OptionActive: lipgloss.NewStyle().
			Foreground(p.CursorFg).
			Background(p.Primary).
			Padding(0, 1).
			Bold(true),
		OptionIdle: lipgloss.NewStyle().
			Foreground(p.Text).
			Padding(0, 1),
		CharCorrect: lipgloss.NewStyle().
			Foreground(p.Correct),
		CharIncorrect: lipgloss.NewStyle().
			Foreground(p.Error).
			Underline(true),
		CharErrSpace: lipgloss.NewStyle().
			Foreground(p.Error).
			Background(p.ErrorBg),
		CharUntyped: lipgloss.NewStyle().
			Foreground(p.Muted),
		CharCursor: lipgloss.NewStyle().
			Foreground(p.CursorFg).
			Background(p.CursorBg).
			Bold(true),
		StatBox: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(p.Border).
			Padding(0, 2),
		Divider: lipgloss.NewStyle().
			Foreground(p.Border),
	}
}
