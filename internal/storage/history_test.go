package storage

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSaveAndSummarizeHistory(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "history.json")

	// Missing file returns empty without error.
	if got := LoadFrom(path); len(got) != 0 {
		t.Fatalf("expected empty history on missing file, got %d", len(got))
	}

	best1, err := SaveRecordTo(path, Record{
		Timestamp:   time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC),
		Language:    "go",
		Mode:        "snippet",
		WPM:         65,
		RawWPM:      70,
		Accuracy:    94,
		Errors:      3,
		DurationSec: 25,
	})
	if err != nil || !best1 {
		t.Fatalf("first record should succeed and be new best: best=%v err=%v", best1, err)
	}

	best2, err := SaveRecordTo(path, Record{
		Timestamp:   time.Date(2026, 1, 1, 10, 5, 0, 0, time.UTC),
		Language:    "go",
		Mode:        "snippet",
		WPM:         60,
		RawWPM:      64,
		Accuracy:    92,
		Errors:      4,
		DurationSec: 26,
	})
	if err != nil || best2 {
		t.Fatalf("lower score should not be new best: best=%v err=%v", best2, err)
	}

	best3, err := SaveRecordTo(path, Record{
		Timestamp:   time.Date(2026, 1, 1, 10, 10, 0, 0, time.UTC),
		Language:    "go",
		Mode:        "snippet",
		WPM:         78,
		RawWPM:      80,
		Accuracy:    97,
		Errors:      2,
		DurationSec: 20,
	})
	if err != nil || !best3 {
		t.Fatalf("higher score should be new best: best=%v err=%v", best3, err)
	}

	all := LoadFrom(path)
	summary := Summarize(all, 2)
	if summary.TotalTests != 3 {
		t.Fatalf("expected 3 total tests, got %d", summary.TotalTests)
	}
	if summary.OverallBest == nil || summary.OverallBest.WPM != 78 {
		t.Fatalf("expected overall best 78 WPM, got %+v", summary.OverallBest)
	}
	if len(summary.Recent) != 2 || summary.Recent[0].WPM != 78 || summary.Recent[1].WPM != 60 {
		t.Fatalf("expected recent newest-first [78, 60], got %+v", summary.Recent)
	}
}

func TestCorruptedHistoryDoesNotCrash(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "history.json")
	if err := os.WriteFile(path, []byte("corrupted{{{"), 0o644); err != nil {
		t.Fatalf("write corrupt file: %v", err)
	}
	if got := LoadFrom(path); len(got) != 0 {
		t.Fatalf("expected empty slice on corrupted file, got %d", len(got))
	}
}
