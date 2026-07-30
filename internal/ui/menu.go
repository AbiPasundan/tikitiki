package ui

import (
	"fmt"
	"strings"

	"github.com/AbiPasundan/tikitiki/internal/config"
	"github.com/AbiPasundan/tikitiki/internal/content"
	"github.com/AbiPasundan/tikitiki/internal/i18n"
	"github.com/AbiPasundan/tikitiki/internal/storage"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type navItem int

const (
	navHome navItem = iota
	navPlay
	navSettings
)

var (
	timeOptions = []int{15, 30, 60}
	wordOptions = []int{10, 25, 50}
)

// MenuModel renders the sidebar + Home/Play/Settings dashboard.
type MenuModel struct {
	styles Styles
	cfg    config.Config
	stats  storage.Summary
	width  int
	height int

	activeNav    navItem
	focusContent bool

	// Play selection state
	playLangIdx int
	playMode    string // "time" or "words" (for non-code languages)
	playTimeIdx int
	playWordIdx int
	playRow     int // 0=lang, 1=mode, 2=duration/count, 3=start button

	// Settings selection state
	settingsRow int // 0=theme, 1=auto-indent, 2=default lang, 3=default mode, 4=default val, 5=ui lang
}

// NewMenuModel creates the menu model initialized with config and history summary.
func NewMenuModel(cfg config.Config, records []storage.Record, styles Styles) MenuModel {
	m := MenuModel{
		styles:      styles,
		cfg:         cfg,
		stats:       storage.Summarize(records, 5),
		activeNav:   navHome,
		playLangIdx: langIndex(cfg.DefaultLang),
		playMode:    cfg.DefaultMode,
		playTimeIdx: optionIndex(timeOptions, cfg.DefaultTime, 1),
		playWordIdx: optionIndex(wordOptions, cfg.DefaultWords, 1),
	}
	return m
}

// SetStyles updates the menu color theme.
func (m *MenuModel) SetStyles(styles Styles) {
	m.styles = styles
}

// RefreshHistory recomputes dashboard stats from updated records.
func (m *MenuModel) RefreshHistory(records []storage.Record) {
	m.stats = storage.Summarize(records, 5)
}

// SetSize records terminal dimensions.
func (m *MenuModel) SetSize(w, h int) {
	m.width = w
	m.height = h
}

// Update handles keyboard navigation across sidebar and content panes.
func (m MenuModel) Update(msg tea.Msg) (MenuModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		}

		if !m.focusContent {
			return m.updateSidebar(msg)
		}
		switch m.activeNav {
		case navPlay:
			return m.updatePlayPane(msg)
		case navSettings:
			return m.updateSettingsPane(msg)
		default:
			m.focusContent = false
		}
	}
	return m, nil
}

func (m MenuModel) updateSidebar(msg tea.KeyMsg) (MenuModel, tea.Cmd) {
	switch msg.String() {
	case "up", "k":
		if m.activeNav > navHome {
			m.activeNav--
		}
	case "down", "j":
		if m.activeNav < navSettings {
			m.activeNav++
		}
	case "right", "l", "tab":
		if m.activeNav != navHome {
			m.focusContent = true
		}
	case "enter":
		switch m.activeNav {
		case navHome:
			tc := TestConfig{
				Language:   m.cfg.DefaultLang,
				Mode:       m.cfg.DefaultMode,
				TimeSec:    m.cfg.DefaultTime,
				WordCount:  m.cfg.DefaultWords,
				AutoIndent: m.cfg.AutoIndent,
			}.EffectiveConfig()
			return m, func() tea.Msg { return StartTestMsg{Config: tc} }
		case navPlay, navSettings:
			m.focusContent = true
		}
	}
	return m, nil
}

func (m MenuModel) updatePlayPane(msg tea.KeyMsg) (MenuModel, tea.Cmd) {
	lang := content.SupportedLanguages[m.playLangIdx]
	maxRow := 3
	if lang.IsCode {
		maxRow = 1 // 0=lang, 1=start button (mode is automatically snippet)
	}
	if m.playRow > maxRow {
		m.playRow = maxRow
	}

	switch msg.String() {
	case "esc":
		m.focusContent = false
		return m, nil
	case "up", "k":
		if m.playRow > 0 {
			m.playRow--
		}
	case "down", "j":
		if m.playRow < maxRow {
			m.playRow++
		}
	case "left", "h":
		if m.playRow == 0 && m.playLangIdx == 0 {
			m.focusContent = false
			return m, nil
		}
		m.cyclePlayOption(-1)
	case "right", "l":
		m.cyclePlayOption(1)
	case "enter":
		if m.playRow < maxRow {
			// If on a selector row, advance or cycle; on final row start test.
			// Actually pressing Enter directly on Play is also great for quick start,
			// so start immediately when on Start row or press 's', and cycle/advance on other rows.
			if m.playRow == maxRow-1 || lang.IsCode {
				return m, m.launchPlayTest()
			}
			m.playRow++
			return m, nil
		}
		return m, m.launchPlayTest()
	case "s":
		return m, m.launchPlayTest()
	}
	return m, nil
}

func (m *MenuModel) cyclePlayOption(delta int) {
	lang := content.SupportedLanguages[m.playLangIdx]
	switch m.playRow {
	case 0:
		n := len(content.SupportedLanguages)
		m.playLangIdx = (m.playLangIdx + delta + n) % n
	case 1:
		if !lang.IsCode {
			if m.playMode == "time" {
				m.playMode = "words"
			} else {
				m.playMode = "time"
			}
		}
	case 2:
		if !lang.IsCode {
			if m.playMode == "time" {
				n := len(timeOptions)
				m.playTimeIdx = (m.playTimeIdx + delta + n) % n
			} else {
				n := len(wordOptions)
				m.playWordIdx = (m.playWordIdx + delta + n) % n
			}
		}
	}
}

func (m MenuModel) launchPlayTest() tea.Cmd {
	lang := content.SupportedLanguages[m.playLangIdx]
	tc := TestConfig{
		Language:   lang.Code,
		Mode:       m.playMode,
		TimeSec:    timeOptions[m.playTimeIdx],
		WordCount:  wordOptions[m.playWordIdx],
		AutoIndent: m.cfg.AutoIndent,
	}.EffectiveConfig()
	return func() tea.Msg { return StartTestMsg{Config: tc} }
}

func (m MenuModel) updateSettingsPane(msg tea.KeyMsg) (MenuModel, tea.Cmd) {
	const maxRow = 5
	switch msg.String() {
	case "esc":
		m.focusContent = false
		return m, nil
	case "up", "k":
		if m.settingsRow > 0 {
			m.settingsRow--
		}
	case "down", "j":
		if m.settingsRow < maxRow {
			m.settingsRow++
		}
	case "left", "h":
		return m.adjustSetting(-1)
	case "right", "l", "enter", " ":
		return m.adjustSetting(1)
	}
	return m, nil
}

func (m MenuModel) adjustSetting(delta int) (MenuModel, tea.Cmd) {
	switch m.settingsRow {
	case 0: // Theme
		n := len(config.AvailableThemes)
		idx := 0
		for i, th := range config.AvailableThemes {
			if th == m.cfg.Theme {
				idx = i
				break
			}
		}
		m.cfg.Theme = config.AvailableThemes[(idx+delta+n)%n]
		m.styles = NewStyles(m.cfg.Theme)
	case 1: // Auto-indent
		m.cfg.AutoIndent = !m.cfg.AutoIndent
	case 2: // Default Language
		n := len(content.SupportedLanguages)
		idx := langIndex(m.cfg.DefaultLang)
		m.cfg.DefaultLang = content.SupportedLanguages[(idx+delta+n)%n].Code
	case 3: // Default Mode
		if m.cfg.DefaultMode == "time" {
			m.cfg.DefaultMode = "words"
		} else {
			m.cfg.DefaultMode = "time"
		}
	case 4: // Default Time / Words
		if m.cfg.DefaultMode == "time" {
			idx := optionIndex(timeOptions, m.cfg.DefaultTime, 1)
			m.cfg.DefaultTime = timeOptions[(idx+delta+len(timeOptions))%len(timeOptions)]
		} else {
			idx := optionIndex(wordOptions, m.cfg.DefaultWords, 1)
			m.cfg.DefaultWords = wordOptions[(idx+delta+len(wordOptions))%len(wordOptions)]
		}
	case 5: // UI Language
		m.cfg.UILang = i18n.NextLanguage(m.cfg.UILang, delta)
		i18n.SetLanguage(m.cfg.UILang)
	}

	updated := m.cfg
	return m, func() tea.Msg {
		return ConfigUpdatedMsg{Config: updated}
	}
}

// View renders the two-column sidebar + content layout.
func (m MenuModel) View() string {
	sidebarWidth := 18
	contentWidth := 54
	if m.width > 80 {
		contentWidth = minInt(72, m.width-sidebarWidth-10)
	} else if m.width > 40 {
		contentWidth = maxInt(32, m.width-sidebarWidth-8)
	}

	paneHeight := 18
	if m.height > 24 {
		paneHeight = maxInt(18, minInt(22, m.height-6))
	}

	sidebar := m.renderSidebar(sidebarWidth, paneHeight)
	right := m.renderRightPane(contentWidth, paneHeight)

	dividerLine := m.styles.Divider.Render(strings.Repeat("│\n", paneHeight))
	dividerLine = strings.TrimSuffix(dividerLine, "\n")

	joined := lipgloss.JoinHorizontal(lipgloss.Top, sidebar, dividerLine, right)
	box := m.styles.Frame.Render(joined)

	if m.width > 0 && m.height > 0 {
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
	}
	return box
}

func (m MenuModel) renderSidebar(width, height int) string {
	var b strings.Builder
	b.WriteString(m.styles.Brand.Render("⌨ TIKITIKI"))
	b.WriteString("\n\n")

	items := []struct {
		id    navItem
		label string
	}{
		{navHome, i18n.T("nav.home")},
		{navPlay, i18n.T("nav.play")},
		{navSettings, i18n.T("nav.settings")},
	}

	for _, it := range items {
		if m.activeNav == it.id {
			b.WriteString(m.styles.NavActive.Render("▸ " + it.label))
		} else {
			b.WriteString(m.styles.NavInactive.Render("  " + it.label))
		}
		b.WriteString("\n")
	}

	// Pad vertically so hints sit cleanly at the bottom of the sidebar.
	linesUsed := 3 + len(items)
	for i := linesUsed; i < height-4; i++ {
		b.WriteString("\n")
	}

	b.WriteString(m.styles.Hint.Render(i18n.T("nav.hint_move")))
	b.WriteString("\n")
	b.WriteString(m.styles.Hint.Render(i18n.T("nav.hint_quit")))

	return m.styles.Sidebar.Width(width).Height(height).Render(b.String())
}

func (m MenuModel) renderRightPane(width, height int) string {
	var body string
	switch m.activeNav {
	case navHome:
		body = m.renderHome()
	case navPlay:
		body = m.renderPlay()
	case navSettings:
		body = m.renderSettings()
	}
	return m.styles.Content.Width(width).Height(height).Render(body)
}

func (m MenuModel) renderHome() string {
	var b strings.Builder
	b.WriteString(m.styles.Title.Render(i18n.T("home.welcome")))
	b.WriteString("\n\n")

	pbText := "-"
	if m.stats.OverallBest != nil {
		pb := m.stats.OverallBest
		pbText = fmt.Sprintf("%.0f WPM  (%s, %s)", pb.WPM, content.LanguageName(pb.Language), pb.Mode)
	}
	avgText := "-"
	if m.stats.TotalTests > 0 {
		avgText = fmt.Sprintf("%.0f WPM", m.stats.AverageWPM)
	}

	b.WriteString(m.styles.Label.Render(i18n.T("home.personal_best")))
	b.WriteString(m.styles.AccentValue.Render(pbText))
	b.WriteString("\n")
	b.WriteString(m.styles.Label.Render(i18n.T("home.average")))
	b.WriteString(m.styles.Value.Render(avgText))
	b.WriteString("\n")
	b.WriteString(m.styles.Label.Render(i18n.T("home.total_tests")))
	b.WriteString(m.styles.Value.Render(fmt.Sprintf("%d", m.stats.TotalTests)))
	b.WriteString("\n\n")

	b.WriteString(m.styles.Subtitle.Render(i18n.T("home.last")))
	b.WriteString("\n")
	if len(m.stats.Recent) == 0 {
		b.WriteString(m.styles.Muted.Render(i18n.T("home.no_history")))
		b.WriteString("\n")
	} else {
		limit := minInt(3, len(m.stats.Recent))
		for i := range limit {
			r := m.stats.Recent[i]
			line := fmt.Sprintf("• %.0f WPM · %.0f%% · %s · %s",
				r.WPM, r.Accuracy, content.LanguageName(r.Language), r.Mode)
			b.WriteString(m.styles.Value.Bold(false).Render(line))
			b.WriteString("\n")
		}
	}

	quick := TestConfig{
		Language:  m.cfg.DefaultLang,
		Mode:      m.cfg.DefaultMode,
		TimeSec:   m.cfg.DefaultTime,
		WordCount: m.cfg.DefaultWords,
	}.EffectiveConfig()

	b.WriteString("\n")
	b.WriteString(m.styles.Badge.Render(i18n.Tf("home.quick_start", map[string]any{
		"Lang": content.LanguageName(quick.Language),
		"Mode": quick.ModeLabel(),
	})))
	return b.String()
}

func (m MenuModel) renderPlay() string {
	var b strings.Builder
	b.WriteString(m.styles.Title.Render(i18n.T("play.title")))
	b.WriteString("\n\n")

	lang := content.SupportedLanguages[m.playLangIdx]

	// Row 0: Language pills
	b.WriteString(m.rowPrefix(0, m.focusContent))
	b.WriteString(m.styles.Label.Width(12).Render(i18n.T("play.language")))
	for i, l := range content.SupportedLanguages {
		if i == m.playLangIdx {
			b.WriteString(m.styles.OptionActive.Render(l.Name))
			b.WriteString(" ")
		} else {
			b.WriteString(m.styles.OptionIdle.Render(l.Name))
			b.WriteString(" ")
		}
	}
	b.WriteString("\n\n")

	if lang.IsCode {
		b.WriteString("  ")
		b.WriteString(m.styles.Label.Width(12).Render(i18n.T("play.mode")))
		b.WriteString(m.styles.Badge.Render(i18n.T("play.mode_snippet")))
		b.WriteString("\n\n")

		indentState := i18n.T("common.inactive")
		if m.cfg.AutoIndent {
			indentState = i18n.T("common.active")
		}
		b.WriteString("  ")
		b.WriteString(m.styles.Label.Width(12).Render(i18n.T("play.auto_indent")))
		b.WriteString(m.styles.Muted.Render(indentState))
		b.WriteString("\n\n")

		btn := i18n.T("play.start_idle")
		if m.focusContent && m.playRow == 1 {
			btn = m.styles.OptionActive.Render(i18n.T("play.start_active"))
		}
		b.WriteString(m.rowPrefix(1, m.focusContent))
		b.WriteString(btn)
		b.WriteString("\n\n")
	} else {
		// Row 1: Mode (time / words)
		b.WriteString(m.rowPrefix(1, m.focusContent))
		b.WriteString(m.styles.Label.Width(12).Render(i18n.T("play.mode")))
		timeLbl := i18n.T("play.mode_time")
		wordsLbl := i18n.T("play.mode_words")
		if m.playMode == "time" {
			b.WriteString(m.styles.OptionActive.Render(timeLbl))
			b.WriteString(" ")
			b.WriteString(m.styles.OptionIdle.Render(wordsLbl))
		} else {
			b.WriteString(m.styles.OptionIdle.Render(timeLbl))
			b.WriteString(" ")
			b.WriteString(m.styles.OptionActive.Render(wordsLbl))
		}
		b.WriteString("\n\n")

		// Row 2: Duration or Word Count
		if m.playMode == "time" {
			b.WriteString(m.rowPrefix(2, m.focusContent))
			b.WriteString(m.styles.Label.Width(12).Render(i18n.T("play.duration")))
			for i, sec := range timeOptions {
				lbl := fmt.Sprintf("%ds", sec)
				if i == m.playTimeIdx {
					b.WriteString(m.styles.OptionActive.Render(lbl))
					b.WriteString(" ")
				} else {
					b.WriteString(m.styles.OptionIdle.Render(lbl))
					b.WriteString(" ")
				}
			}
		} else {
			b.WriteString(m.rowPrefix(2, m.focusContent))
			b.WriteString(m.styles.Label.Width(12).Render(i18n.T("play.word_count")))
			for i, cnt := range wordOptions {
				lbl := i18n.Tf("mode.words", map[string]any{"Count": cnt})
				if i == m.playWordIdx {
					b.WriteString(m.styles.OptionActive.Render(lbl))
					b.WriteString(" ")
				} else {
					b.WriteString(m.styles.OptionIdle.Render(lbl))
					b.WriteString(" ")
				}
			}
		}
		b.WriteString("\n\n")

		// Row 3: Start button
		btn := i18n.T("play.start_idle")
		if m.focusContent && m.playRow == 3 {
			btn = m.styles.OptionActive.Render(i18n.T("play.start_active"))
		}
		b.WriteString(m.rowPrefix(3, m.focusContent))
		b.WriteString(btn)
		b.WriteString("\n\n")
	}

	if m.focusContent {
		b.WriteString(m.styles.Hint.Render(i18n.T("play.hint_focused")))
	} else {
		b.WriteString(m.styles.Hint.Render(i18n.T("play.hint_unfocused")))
	}
	return b.String()
}

func (m MenuModel) renderSettings() string {
	var b strings.Builder
	b.WriteString(m.styles.Title.Render(i18n.T("settings.title")))
	b.WriteString("\n\n")

	indentStr := i18n.T("common.inactive")
	if m.cfg.AutoIndent {
		indentStr = i18n.T("common.active")
	}
	defModeStr := i18n.T("play.mode_time")
	defValStr := fmt.Sprintf("%ds", m.cfg.DefaultTime)
	if m.cfg.DefaultMode == "words" {
		defModeStr = i18n.T("play.mode_words")
		defValStr = i18n.Tf("mode.words", map[string]any{"Count": m.cfg.DefaultWords})
	}

	rows := []struct {
		label string
		val   string
	}{
		{i18n.T("settings.theme"), string(m.cfg.Theme)},
		{i18n.T("settings.auto_indent"), indentStr},
		{i18n.T("settings.default_lang"), content.LanguageName(m.cfg.DefaultLang)},
		{i18n.T("settings.default_mode"), defModeStr},
		{i18n.T("settings.default_val"), defValStr},
		{i18n.T("settings.ui_lang"), i18n.LanguageLabel(m.cfg.UILang)},
	}

	for i, r := range rows {
		line := m.rowPrefix(i, m.focusContent) +
			m.styles.Label.Width(18).Render(r.label) +
			m.styles.OptionActive.Render(r.val)
		b.WriteString(line)
		b.WriteString("\n\n")
	}

	if m.focusContent {
		b.WriteString(m.styles.Hint.Render(i18n.T("settings.hint_focused")))
	} else {
		b.WriteString(m.styles.Hint.Render(i18n.T("settings.hint_unfocused")))
	}
	return b.String()
}

func (m MenuModel) rowPrefix(idx int, active bool) string {
	if active && ((m.activeNav == navPlay && m.playRow == idx) || (m.activeNav == navSettings && m.settingsRow == idx)) {
		return m.styles.NavActive.Render("▸ ")
	}
	return "  "
}

func langIndex(code string) int {
	norm, err := content.NormalizeLanguage(code)
	if err != nil {
		return 0
	}
	for i, l := range content.SupportedLanguages {
		if l.Code == norm {
			return i
		}
	}
	return 0
}

func optionIndex(list []int, val, fallback int) int {
	for i, v := range list {
		if v == val {
			return i
		}
	}
	return fallback
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
