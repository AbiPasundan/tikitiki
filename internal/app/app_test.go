package app

import (
	"testing"

	"github.com/AbiPasundan/tikitiki/internal/config"
	"github.com/AbiPasundan/tikitiki/internal/engine"
	"github.com/AbiPasundan/tikitiki/internal/ui"
	tea "github.com/charmbracelet/bubbletea"
)

func TestStateMachineTransitions(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	cfg := config.DefaultConfig()
	m := NewModel(cfg, nil)

	if m.state != stateMenu {
		t.Fatalf("expected initial stateMenu, got %v", m.state)
	}

	// Pressing Enter on Home starts a quick test.
	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)
	if cmd == nil {
		t.Fatalf("expected StartTestMsg command on Enter")
	}
	msg := cmd()
	updated, _ = m.Update(msg)
	m = updated.(Model)
	if m.state != stateTest {
		t.Fatalf("expected transition to stateTest, got %v", m.state)
	}

	// Simulate test completion -> Result screen.
	updated, _ = m.Update(ui.TestFinishedMsg{
		Config:  m.lastTest,
		Metrics: engine.Metrics{WPM: 72, RawWPM: 75, Accuracy: 96},
	})
	m = updated.(Model)
	if m.state != stateResult {
		t.Fatalf("expected transition to stateResult, got %v", m.state)
	}

	// Tab on Result restarts test.
	updated, cmd = m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m = updated.(Model)
	if cmd == nil {
		t.Fatalf("expected RestartTestMsg command on Tab")
	}
	updated, _ = m.Update(cmd())
	m = updated.(Model)
	if m.state != stateTest {
		t.Fatalf("expected restart to stateTest, got %v", m.state)
	}

	// Esc on Test returns to Menu.
	updated, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = updated.(Model)
	if cmd == nil {
		t.Fatalf("expected BackToMenuMsg command on Esc")
	}
	updated, _ = m.Update(cmd())
	m = updated.(Model)
	if m.state != stateMenu {
		t.Fatalf("expected transition back to stateMenu, got %v", m.state)
	}
}

func TestDirectLaunchSkipsMenu(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	cfg := config.DefaultConfig()
	tc := ui.TestConfig{Language: "go"}
	m := NewModel(cfg, &tc)
	if m.state != stateTest {
		t.Fatalf("expected direct launch to start in stateTest, got %v", m.state)
	}
	if m.lastTest.Mode != "snippet" {
		t.Fatalf("expected go language to resolve to snippet mode, got %q", m.lastTest.Mode)
	}
}
