package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/AbiPasundan/tikitiki/internal/content"
	"github.com/AbiPasundan/tikitiki/internal/engine"
	"github.com/AbiPasundan/tikitiki/internal/i18n"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type tickMsg time.Time

func tickCmd() tea.Cmd {
	return tea.Tick(100*time.Millisecond, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

// TestModel handles the real-time typing test screen.
type TestModel struct {
	cfg     TestConfig
	session *engine.Session
	styles  Styles
	width   int
	height  int
	errMsg  string
}

// NewTestModel initializes a typing session for cfg.
func NewTestModel(cfg TestConfig, styles Styles, width, height int) TestModel {
	cfg = cfg.EffectiveConfig()

	genOpts := content.Options{Language: cfg.Language}
	switch cfg.Mode {
	case "time":
		genOpts.Count = 120
	case "words":
		genOpts.Count = cfg.WordCount
	}

	target, err := content.Generate(genOpts)
	if err != nil {
		return TestModel{
			cfg:    cfg,
			styles: styles,
			width:  width,
			height: height,
			errMsg: err.Error(),
		}
	}

	var timeLimit time.Duration
	if cfg.Mode == "time" && cfg.TimeSec > 0 {
		timeLimit = time.Duration(cfg.TimeSec) * time.Second
	}

	session := engine.NewSession(target, timeLimit, cfg.AutoIndent && content.IsCodeLanguage(cfg.Language))
	return TestModel{
		cfg:     cfg,
		session: session,
		styles:  styles,
		width:   width,
		height:  height,
	}
}

// SetSize updates terminal dimensions.
func (m *TestModel) SetSize(w, h int) {
	m.width = w
	m.height = h
}

// Update processes keystrokes, ticks, and resizes.
func (m TestModel) Update(msg tea.Msg) (TestModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tickMsg:
		if m.session == nil || !m.session.HasStarted() {
			return m, nil
		}
		if m.session.IsFinished() {
			metrics := engine.ComputeMetrics(m.session)
			return m, func() tea.Msg {
				return TestFinishedMsg{Config: m.cfg, Metrics: metrics}
			}
		}
		return m, tickCmd()

	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyCtrlC:
			return m, tea.Quit
		case tea.KeyEsc:
			return m, func() tea.Msg { return BackToMenuMsg{} }
		case tea.KeyCtrlR:
			return m, func() tea.Msg { return RestartTestMsg{} }
		}

		if m.errMsg != "" || m.session == nil {
			if msg.Type == tea.KeyTab {
				return m, func() tea.Msg { return RestartTestMsg{} }
			}
			return m, nil
		}

		// Tab inserts '\t' only when auto-indent is off and the cursor expects '\t';
		// otherwise Tab performs a quick restart.
		if msg.Type == tea.KeyTab {
			pos := m.session.CursorPos()
			if !m.session.AutoIndent && pos < len(m.session.Target) && m.session.Target[pos] == '\t' {
				return m.typeRune('\t')
			}
			return m, func() tea.Msg { return RestartTestMsg{} }
		}

		switch msg.Type {
		case tea.KeyBackspace, tea.KeyCtrlH:
			m.session.Backspace()
			return m, nil
		case tea.KeySpace:
			return m.typeRune(' ')
		case tea.KeyEnter:
			if m.cfg.Mode == "snippet" {
				return m.typeRune('\n')
			}
			return m, nil
		case tea.KeyRunes:
			var cmd tea.Cmd
			for _, r := range msg.Runes {
				m, cmd = m.typeRune(r)
				if m.session.IsFinished() {
					return m, cmd
				}
			}
			return m, cmd
		}
	}
	return m, nil
}

func (m TestModel) typeRune(r rune) (TestModel, tea.Cmd) {
	wasStarted := m.session.HasStarted()
	m.session.Type(r)

	// In timed word mode, keep plenty of words ahead of the cursor.
	if m.cfg.Mode == "time" && !content.IsCodeLanguage(m.cfg.Language) {
		remaining := len(m.session.Target) - m.session.CursorPos()
		if remaining < 40 {
			if extra, err := content.Generate(content.Options{Language: m.cfg.Language, Count: 60}); err == nil {
				m.session.AppendTarget(extra)
			}
		}
	}

	if m.session.IsFinished() {
		metrics := engine.ComputeMetrics(m.session)
		return m, func() tea.Msg {
			return TestFinishedMsg{Config: m.cfg, Metrics: metrics}
		}
	}

	if !wasStarted && m.session.HasStarted() {
		return m, tickCmd()
	}
	return m, nil
}

// View renders the header metrics, wrapped target text, and footer shortcuts.
func (m TestModel) View() string {
	if m.errMsg != "" {
		msg := m.styles.CharIncorrect.Render(i18n.Tf("test.error_prefix", map[string]any{"Err": m.errMsg})) +
			"\n\n" + m.styles.Hint.Render(i18n.T("test.back_to_menu"))
		if m.width > 0 && m.height > 0 {
			return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, msg)
		}
		return msg
	}

	boxWidth := 74
	if m.width > 0 {
		boxWidth = maxInt(36, minInt(86, m.width-6))
	}
	innerWidth := maxInt(24, boxWidth-6)

	metrics := engine.ComputeMetrics(m.session)

	var timerStr string
	if m.cfg.Mode == "time" {
		rem := m.session.Remaining()
		timerStr = fmt.Sprintf("%.1fs", rem.Seconds())
	} else {
		timerStr = fmt.Sprintf("%.1fs", metrics.Elapsed.Seconds())
	}

	headerLeft := m.styles.Badge.Render(content.LanguageName(m.cfg.Language)) + "  " +
		m.styles.Muted.Render(m.cfg.ModeLabel())
	headerRight := m.styles.AccentValue.Render(timerStr) +
		m.styles.Muted.Render("  ·  ") +
		m.styles.Value.Render(fmt.Sprintf("%.0f WPM", metrics.WPM)) +
		m.styles.Muted.Render("  ·  ") +
		m.styles.Value.Render(fmt.Sprintf("%.0f%%", metrics.Accuracy))

	header := headerLeft + "    " + headerRight
	if lipgloss.Width(headerLeft)+lipgloss.Width(headerRight) < innerWidth {
		pad := innerWidth - lipgloss.Width(headerLeft) - lipgloss.Width(headerRight)
		header = headerLeft + strings.Repeat(" ", pad) + headerRight
	}

	maxLines := 10
	if m.height > 20 {
		maxLines = minInt(16, m.height-10)
	}
	textBlock := m.renderTarget(innerWidth, maxLines)

	statusHint := i18n.T("test.hint_default")
	if !m.session.HasStarted() {
		statusHint = i18n.Tf("test.hint_before_start", map[string]any{"Hint": statusHint})
	} else if !m.session.AutoIndent && m.cfg.Mode == "snippet" {
		statusHint = i18n.T("test.hint_manual_indent")
	}

	var body strings.Builder
	body.WriteString(header)
	body.WriteString("\n")
	body.WriteString(m.styles.Divider.Render(strings.Repeat("─", innerWidth)))
	body.WriteString("\n\n")
	body.WriteString(textBlock)
	body.WriteString("\n\n")
	body.WriteString(m.styles.Hint.Render(statusHint))

	panel := m.styles.Frame.Padding(1, 2).Width(boxWidth).Render(body.String())
	if m.width > 0 && m.height > 0 {
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, panel)
	}
	return panel
}

func (m TestModel) renderTarget(maxWidth, maxLines int) string {
	lines := wrapRuneIndices(m.session.Target, maxWidth)
	if len(lines) == 0 {
		return ""
	}

	cursor := m.session.CursorPos()
	cursorLine := len(lines) - 1
	for li, line := range lines {
		for _, idx := range line {
			if idx == cursor {
				cursorLine = li
				break
			}
		}
	}

	startLine := 0
	if len(lines) > maxLines {
		startLine = cursorLine - maxLines/2
		if startLine < 0 {
			startLine = 0
		}
		if startLine+maxLines > len(lines) {
			startLine = len(lines) - maxLines
		}
	}
	endLine := minInt(len(lines), startLine+maxLines)

	var out strings.Builder
	for li := startLine; li < endLine; li++ {
		for _, idx := range lines[li] {
			out.WriteString(m.renderRune(idx))
		}
		if li < endLine-1 {
			out.WriteRune('\n')
		}
	}
	return out.String()
}

func (m TestModel) renderRune(idx int) string {
	r := m.session.Target[idx]
	state := m.session.CharStatus(idx)

	switch r {
	case '\n':
		switch state {
		case engine.CharCursor:
			return m.styles.CharCursor.Render("↵")
		case engine.CharIncorrect:
			return m.styles.CharErrSpace.Render("↵")
		case engine.CharCorrect:
			return m.styles.CharCorrect.Render("↵")
		default:
			return m.styles.CharUntyped.Render("↵")
		}
	case '\t':
		switch state {
		case engine.CharCursor:
			return m.styles.CharCursor.Render("  ")
		case engine.CharIncorrect:
			return m.styles.CharErrSpace.Render("  ")
		case engine.CharCorrect:
			return m.styles.CharCorrect.Render("  ")
		default:
			return m.styles.CharUntyped.Render("  ")
		}
	case ' ':
		switch state {
		case engine.CharCursor:
			return m.styles.CharCursor.Render(" ")
		case engine.CharIncorrect:
			return m.styles.CharErrSpace.Render("·")
		case engine.CharCorrect:
			return m.styles.CharCorrect.Render(" ")
		default:
			return m.styles.CharUntyped.Render(" ")
		}
	default:
		ch := string(r)
		switch state {
		case engine.CharCursor:
			return m.styles.CharCursor.Render(ch)
		case engine.CharIncorrect:
			return m.styles.CharIncorrect.Render(ch)
		case engine.CharCorrect:
			return m.styles.CharCorrect.Render(ch)
		default:
			return m.styles.CharUntyped.Render(ch)
		}
	}
}

// wrapRuneIndices splits target rune indices into visual lines fitting within maxWidth
// columns without breaking word boundaries when a space is available.
func wrapRuneIndices(target []rune, maxWidth int) [][]int {
	if maxWidth < 8 {
		maxWidth = 8
	}
	if len(target) == 0 {
		return nil
	}

	var lines [][]int
	var cur []int
	curWidth := 0
	lastSpaceInCur := -1

	for i, r := range target {
		if r == '\n' {
			cur = append(cur, i)
			lines = append(lines, cur)
			cur = nil
			curWidth = 0
			lastSpaceInCur = -1
			continue
		}

		rw := 1
		if r == '\t' {
			rw = 2
		}

		if curWidth+rw > maxWidth && len(cur) > 0 {
			if lastSpaceInCur >= 0 && lastSpaceInCur < len(cur)-1 {
				// Wrap right after the last space on this line.
				splitAt := lastSpaceInCur + 1
				head := make([]int, splitAt)
				copy(head, cur[:splitAt])
				lines = append(lines, head)

				tail := make([]int, len(cur)-splitAt)
				copy(tail, cur[splitAt:])
				cur = tail
				curWidth = 0
				lastSpaceInCur = -1
				for _, idx := range cur {
					if target[idx] == '\t' {
						curWidth += 2
					} else {
						curWidth++
					}
				}
			} else {
				lines = append(lines, cur)
				cur = nil
				curWidth = 0
				lastSpaceInCur = -1
			}
		}

		if r == ' ' {
			lastSpaceInCur = len(cur)
		}
		cur = append(cur, i)
		curWidth += rw
	}

	if len(cur) > 0 {
		lines = append(lines, cur)
	}
	return lines
}
