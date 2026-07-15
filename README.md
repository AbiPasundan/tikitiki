# TIKITIKI — Terminal Typing Speed Test

A terminal typing speed test built with Go, [Bubble Tea](https://github.com/charmbracelet/bubbletea), [Lip Gloss](https://github.com/charmbracelet/lipgloss), and [Cobra](https://github.com/spf13/cobra). Supports natural languages (English, Indonesian) and multi-line programming code snippets (Go, Python, JavaScript).

## Features

- **Real-time feedback**: green for correct characters, red for errors, muted gray for untyped text, and a clear cursor highlight.
- **Accurate metrics**: WPM, Raw WPM, and Accuracy (`[]rune`-safe for Unicode), with the timer starting on your first keystroke.
- **Multiple modes**:
  - Time mode (`15s`, `30s`, `60s`)
  - Word-count mode (`10`, `25`, `50` words)
  - Code snippet mode (multi-line Go, Python, JavaScript with optional auto-indent)
- **Quick shortcuts**: `Tab` to restart immediately, `Esc` to return to menu.
- **Persistent history & settings**: personal best tracking, recent test feed, and themes (`default`, `nord`, `gruvbox`, `light`) stored in your user config directory (`typing-test/history.json` & `typing-test/config.json`).

## Installation & Build

```bash
make build
./bin/typing-test
```

Or run directly with Go:

```bash
make run
```

## Usage

Launch the interactive TUI menu (Home, Play, Settings):

```bash
./bin/typing-test
```

Jump straight into a test with CLI flags:

```bash
./bin/typing-test --lang id --time 30
./bin/typing-test --lang en --words 25
./bin/typing-test --lang go
./bin/typing-test --lang python
```

View saved test history and personal bests:

```bash
./bin/typing-test history
```

## Metrics Formulas

- **WPM** = `(correctChars / 5) / minutes`
- **Raw WPM** = `(totalKeystrokes / 5) / minutes`
- **Accuracy** = `((totalKeystrokes - permanentErrors) / totalKeystrokes) * 100%`

## Development

```bash
make test
make vet
```
