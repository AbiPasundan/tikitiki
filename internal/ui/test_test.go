package ui

import "testing"

func TestWrapRuneIndicesWordBoundary(t *testing.T) {
	target := []rune("alpha beta gamma delta")
	lines := wrapRuneIndices(target, 12)
	if len(lines) < 2 {
		t.Fatalf("expected at least 2 wrapped lines, got %d", len(lines))
	}
	var reconstructed []rune
	for _, line := range lines {
		for _, idx := range line {
			reconstructed = append(reconstructed, target[idx])
		}
	}
	if string(reconstructed) != string(target) {
		t.Fatalf("wrapped indices lost runes: got %q, want %q", string(reconstructed), string(target))
	}
}

func TestWrapRuneIndicesPreservesNewlines(t *testing.T) {
	target := []rune("func a() {\n\treturn\n}")
	lines := wrapRuneIndices(target, 40)
	if len(lines) != 3 {
		t.Fatalf("expected 3 lines for 3-line snippet, got %d", len(lines))
	}
}
