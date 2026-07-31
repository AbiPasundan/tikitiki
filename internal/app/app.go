package app

import (
	"time"

	"github.com/AbiPasundan/tikitiki/internal/config"
	"github.com/AbiPasundan/tikitiki/internal/i18n"
	"github.com/AbiPasundan/tikitiki/internal/storage"
	"github.com/AbiPasundan/tikitiki/internal/ui"
	tea "github.com/charmbracelet/bubbletea"
)

type screenState int

const (
	stateMenu screenState = iota
	stateTest
	stateResult
)

// Model is the root Bubble Tea model coordinating Menu, Test, and Result screens.
type Model struct {
	state      screenState
	cfg        config.Config
	styles     ui.Styles
	width      int
	height     int
	menu       ui.MenuModel
	test       ui.TestModel
	result     ui.ResultModel
	lastTest   ui.TestConfig
	directMode bool
}

// NewModel creates the root application model. If directTest is non-nil, the app
// skips the menu and launches directly into the typing test screen.
func NewModel(cfg config.Config, directTest *ui.TestConfig) Model {
	i18n.SetLanguage(cfg.UILang)
	styles := ui.NewStyles(cfg.Theme)
	records := storage.Load()
	menu := ui.NewMenuModel(cfg, records, styles)

	m := Model{
		state:  stateMenu,
		cfg:    cfg,
		styles: styles,
		menu:   menu,
	}

	if directTest != nil {
		tc := directTest.EffectiveConfig()
		m.state = stateTest
		m.lastTest = tc
		m.test = ui.NewTestModel(tc, styles, 0, 0)
		m.directMode = true
	}
	return m
}

// Init satisfies tea.Model.
func (m Model) Init() tea.Cmd {
	return nil
}

// Update routes messages and handles screen transitions.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.menu.SetSize(msg.Width, msg.Height)
		m.test.SetSize(msg.Width, msg.Height)
		m.result.SetSize(msg.Width, msg.Height)

	case ui.ConfigUpdatedMsg:
		m.cfg = msg.Config
		i18n.SetLanguage(m.cfg.UILang)
		m.styles = ui.NewStyles(m.cfg.Theme)
		m.menu.SetStyles(m.styles)
		_ = config.Save(m.cfg)
		return m, nil

	case ui.StartTestMsg:
		tc := msg.Config.EffectiveConfig()
		m.lastTest = tc
		m.test = ui.NewTestModel(tc, m.styles, m.width, m.height)
		m.state = stateTest
		return m, nil

	case ui.RestartTestMsg:
		tc := m.lastTest.EffectiveConfig()
		tc.AutoIndent = m.cfg.AutoIndent
		m.test = ui.NewTestModel(tc, m.styles, m.width, m.height)
		m.state = stateTest
		return m, nil

	case ui.BackToMenuMsg:
		m.menu.RefreshHistory(storage.Load())
		m.menu.SetSize(m.width, m.height)
		m.state = stateMenu
		return m, nil

	case ui.TestFinishedMsg:
		rec := storage.Record{
			Timestamp:   time.Now(),
			Language:    msg.Config.Language,
			Mode:        msg.Config.StorageMode(),
			WPM:         msg.Metrics.WPM,
			RawWPM:      msg.Metrics.RawWPM,
			Accuracy:    msg.Metrics.Accuracy,
			Errors:      msg.Metrics.TotalErrors,
			DurationSec: msg.Metrics.Elapsed.Seconds(),
		}
		isNewBest, _ := storage.SaveRecord(rec)
		m.menu.RefreshHistory(storage.Load())
		m.result = ui.NewResultModel(msg.Config, msg.Metrics, isNewBest, m.styles, m.width, m.height)
		m.state = stateResult
		return m, nil
	}

	var cmd tea.Cmd
	switch m.state {
	case stateMenu:
		m.menu, cmd = m.menu.Update(msg)
	case stateTest:
		m.test, cmd = m.test.Update(msg)
	case stateResult:
		m.result, cmd = m.result.Update(msg)
	}
	return m, cmd
}

// View delegates rendering to the active screen.
func (m Model) View() string {
	switch m.state {
	case stateTest:
		return m.test.View()
	case stateResult:
		return m.result.View()
	default:
		return m.menu.View()
	}
}
