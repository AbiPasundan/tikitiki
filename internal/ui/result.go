package ui

import (
	"fmt"
	"strings"

	"github.com/AbiPasundan/tikitiki/internal/content"
	"github.com/AbiPasundan/tikitiki/internal/engine"
	"github.com/AbiPasundan/tikitiki/internal/i18n"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ResultModel displays metrics after a completed typing test.
type ResultModel struct {
	cfg       TestConfig
	metrics   engine.Metrics
	isNewBest bool
	styles    Styles
	width     int
	height    int
}

// NewResultModel creates the result screen model.
func NewResultModel(cfg TestConfig, metrics engine.Metrics, isNewBest bool, styles Styles, width, height int) ResultModel {
	return ResultModel{
		cfg:       cfg,
		metrics:   metrics,
		isNewBest: isNewBest,
		styles:    styles,
		width:     width,
		height:    height,
	}
}

// SetSize updates terminal dimensions.
func (m *ResultModel) SetSize(w, h int) {
	m.width = w
	m.height = h
}

// Update handles retry, menu navigation, and quit keys.
func (m ResultModel) Update(msg tea.Msg) (ResultModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "tab", "enter", "r":
			return m, func() tea.Msg { return RestartTestMsg{} }
		case "esc", "m":
			return m, func() tea.Msg { return BackToMenuMsg{} }
		}
	}
	return m, nil
}

// View renders the test summary card.
func (m ResultModel) View() string {
	var b strings.Builder

	titleLine := m.styles.Title.Render(i18n.T("result.title"))
	if m.isNewBest {
		titleLine += "   " + m.styles.BestBadge.Render(i18n.T("result.personal_best"))
	}
	b.WriteString(titleLine)
	b.WriteString("\n\n")

	wpmBox := m.styles.StatBox.Render(
		m.styles.Muted.Render(i18n.T("result.wpm")) + "\n" +
			m.styles.AccentValue.Render(fmt.Sprintf("%.1f", m.metrics.WPM)),
	)
	rawBox := m.styles.StatBox.Render(
		m.styles.Muted.Render(i18n.T("result.raw_wpm")) + "\n" +
			m.styles.Value.Render(fmt.Sprintf("%.1f", m.metrics.RawWPM)),
	)
	accBox := m.styles.StatBox.Render(
		m.styles.Muted.Render(i18n.T("result.accuracy")) + "\n" +
			m.styles.Value.Render(fmt.Sprintf("%.1f%%", m.metrics.Accuracy)),
	)
	b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, wpmBox, "  ", rawBox, "  ", accBox))
	b.WriteString("\n\n")

	b.WriteString(m.styles.Label.Render(i18n.T("result.language")))
	b.WriteString(m.styles.Value.Render(content.LanguageName(m.cfg.Language)))
	b.WriteString("\n")
	b.WriteString(m.styles.Label.Render(i18n.T("result.mode")))
	b.WriteString(m.styles.Value.Render(m.cfg.ModeLabel()))
	b.WriteString("\n")
	b.WriteString(m.styles.Label.Render(i18n.T("result.duration")))
	b.WriteString(m.styles.Value.Render(fmt.Sprintf("%.1fs", m.metrics.Elapsed.Seconds())))
	b.WriteString("\n")
	b.WriteString(m.styles.Label.Render(i18n.T("result.correct_chars")))
	b.WriteString(m.styles.Value.Render(fmt.Sprintf("%d", m.metrics.CorrectChars)))
	b.WriteString("\n")
	b.WriteString(m.styles.Label.Render(i18n.T("result.errors")))
	b.WriteString(m.styles.Value.Render(fmt.Sprintf("%d", m.metrics.TotalErrors)))
	b.WriteString("\n\n")

	b.WriteString(m.styles.Hint.Render(i18n.T("result.hint")))

	panel := m.styles.Frame.Padding(1, 3).Render(b.String())
	if m.width > 0 && m.height > 0 {
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, panel)
	}
	return panel
}
