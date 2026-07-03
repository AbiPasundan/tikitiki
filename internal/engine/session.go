package engine

import (
	"time"
	"unicode"
)

// CharState represents the visual/evaluation status of a rune in Target.
type CharState int

const (
	CharUntyped CharState = iota
	CharCorrect
	CharIncorrect
	CharCursor
)

// Session holds the pure typing test state without any UI dependencies.
type Session struct {
	Target          []rune
	Typed           []rune
	AutoSkipped     []bool // marks indices filled by AutoIndent so they do not inflate WPM
	StartedAt       time.Time
	FinishedAt      time.Time
	TimeLimit       time.Duration
	AutoIndent      bool
	TotalErrors     int // permanent errors ever typed (including backspaced)
	TotalKeystrokes int // manual character inputs (excluding auto-indented chars)

	started  bool
	finished bool
	now      func() time.Time
}

// NewSession creates a new typing session for the given target text.
// timeLimit <= 0 indicates an untimed session (completes when Target is fully typed).
func NewSession(target string, timeLimit time.Duration, autoIndent bool) *Session {
	runes := []rune(target)
	return &Session{
		Target:      runes,
		Typed:       make([]rune, 0, len(runes)),
		AutoSkipped: make([]bool, 0, len(runes)),
		TimeLimit:   timeLimit,
		AutoIndent:  autoIndent,
		now:         time.Now,
	}
}

// WithClock overrides the clock function (primarily for deterministic testing).
func (s *Session) WithClock(now func() time.Time) *Session {
	if now != nil {
		s.now = now
	}
	return s
}

// HasStarted reports whether the first keystroke has occurred.
func (s *Session) HasStarted() bool {
	return s.started
}

// Type processes a single typed rune. Timer starts on the first keystroke.
func (s *Session) Type(r rune) {
	if s.IsFinished() || len(s.Typed) >= len(s.Target) {
		return
	}

	now := s.now()
	if !s.started {
		s.started = true
		s.StartedAt = now
	}

	pos := len(s.Typed)
	expected := s.Target[pos]

	s.Typed = append(s.Typed, r)
	s.AutoSkipped = append(s.AutoSkipped, false)
	s.TotalKeystrokes++

	if r != expected {
		s.TotalErrors++
	} else if s.AutoIndent && r == '\n' {
		s.skipLeadingIndent()
	}

	if len(s.Typed) >= len(s.Target) {
		s.finishAt(now)
	}
}

// skipLeadingIndent advances past leading spaces or tabs on the next line
// without crediting them as manual keystrokes.
func (s *Session) skipLeadingIndent() {
	for len(s.Typed) < len(s.Target) {
		next := s.Target[len(s.Typed)]
		if next != ' ' && next != '\t' {
			break
		}
		s.Typed = append(s.Typed, next)
		s.AutoSkipped = append(s.AutoSkipped, true)
	}
}

// Backspace removes the last typed rune. Does not start the timer.
func (s *Session) Backspace() {
	if s.IsFinished() || len(s.Typed) == 0 {
		return
	}
	last := len(s.Typed) - 1
	s.Typed = s.Typed[:last]
	s.AutoSkipped = s.AutoSkipped[:last]
}

// IsFinished reports whether the test is complete (either target completed,
// explicitly finished, or time limit reached).
func (s *Session) IsFinished() bool {
	if s.finished {
		return true
	}
	if len(s.Target) == 0 {
		return true
	}
	if len(s.Typed) >= len(s.Target) {
		s.finishAt(s.now())
		return true
	}
	if s.started && s.TimeLimit > 0 && s.now().Sub(s.StartedAt) >= s.TimeLimit {
		s.finishAt(s.StartedAt.Add(s.TimeLimit))
		return true
	}
	return false
}

// Finish explicitly ends the session at the current clock time.
func (s *Session) Finish() {
	if s.finished {
		return
	}
	now := s.now()
	if !s.started {
		s.StartedAt = now
	}
	s.finishAt(now)
}

func (s *Session) finishAt(t time.Time) {
	if s.finished {
		return
	}
	s.finished = true
	if s.TimeLimit > 0 && s.started {
		deadline := s.StartedAt.Add(s.TimeLimit)
		if t.After(deadline) {
			t = deadline
		}
	}
	s.FinishedAt = t
}

// Elapsed returns how much time has passed since the first keystroke.
// Returns 0 before the first keystroke.
func (s *Session) Elapsed() time.Duration {
	if !s.started {
		return 0
	}
	end := s.now()
	if s.finished {
		end = s.FinishedAt
	} else if s.TimeLimit > 0 {
		deadline := s.StartedAt.Add(s.TimeLimit)
		if end.After(deadline) {
			end = deadline
		}
	}
	if end.Before(s.StartedAt) {
		return 0
	}
	return end.Sub(s.StartedAt)
}

// Remaining returns the remaining duration in timed mode, or 0 if untimed/expired.
func (s *Session) Remaining() time.Duration {
	if s.TimeLimit <= 0 {
		return 0
	}
	if !s.started {
		return s.TimeLimit
	}
	rem := s.TimeLimit - s.Elapsed()
	if rem < 0 {
		return 0
	}
	return rem
}

// CursorPos returns the rune index of the next character to type.
func (s *Session) CursorPos() int {
	return len(s.Typed)
}

// CharStatus returns the state of Target[idx] for UI rendering.
func (s *Session) CharStatus(idx int) CharState {
	if idx < 0 || idx >= len(s.Target) {
		return CharUntyped
	}
	if idx < len(s.Typed) {
		if s.Typed[idx] == s.Target[idx] {
			return CharCorrect
		}
		return CharIncorrect
	}
	if idx == len(s.Typed) {
		return CharCursor
	}
	return CharUntyped
}

// CurrentErrors counts currently unfixed wrong characters in Typed.
func (s *Session) CurrentErrors() int {
	errs := 0
	for i, r := range s.Typed {
		if i < len(s.Target) && r != s.Target[i] {
			errs++
		}
	}
	return errs
}

// CorrectChars counts manually typed characters that currently match Target.
func (s *Session) CorrectChars() int {
	correct := 0
	for i, r := range s.Typed {
		if i < len(s.Target) && r == s.Target[i] {
			if i < len(s.AutoSkipped) && s.AutoSkipped[i] {
				continue
			}
			correct++
		}
	}
	return correct
}

// Progress returns a ratio in [0, 1] of target completion.
func (s *Session) Progress() float64 {
	if len(s.Target) == 0 {
		return 1
	}
	return float64(len(s.Typed)) / float64(len(s.Target))
}

// AppendTarget appends extra text (e.g., more words during timed mode) separated by a space.
func (s *Session) AppendTarget(extra string) {
	if extra == "" {
		return
	}
	extraRunes := []rune(extra)
	if len(s.Target) > 0 && !unicode.IsSpace(s.Target[len(s.Target)-1]) {
		s.Target = append(s.Target, ' ')
	}
	s.Target = append(s.Target, extraRunes...)
}
