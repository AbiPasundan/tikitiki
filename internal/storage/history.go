package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

const (
	appDirName      = "typing-test"
	historyFileName = "history.json"
)

// Record represents a single completed typing test result.
type Record struct {
	Timestamp   time.Time `json:"timestamp"`
	Language    string    `json:"language"`
	Mode        string    `json:"mode"` // e.g. "30s", "25w", "snippet"
	WPM         float64   `json:"wpm"`
	RawWPM      float64   `json:"raw_wpm"`
	Accuracy    float64   `json:"accuracy"`
	Errors      int       `json:"errors"`
	DurationSec float64   `json:"duration_sec"`
}

// Summary aggregates statistics across all saved test records.
type Summary struct {
	TotalTests  int
	AverageWPM  float64
	OverallBest *Record
	Recent      []Record // newest first
}

// HistoryPath returns os.UserConfigDir()/typing-test/history.json.
func HistoryPath() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, appDirName, historyFileName), nil
}

// Load reads history from the default path, returning an empty slice on
// missing or corrupted files.
func Load() []Record {
	path, err := HistoryPath()
	if err != nil {
		return nil
	}
	return LoadFrom(path)
}

// LoadFrom reads history from path, returning nil if missing or invalid JSON.
func LoadFrom(path string) []Record {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var records []Record
	if err := json.Unmarshal(data, &records); err != nil {
		return nil
	}
	return records
}
