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

// SaveRecord appends rec to the default history file and reports whether it
// set a new personal best for its (Language, Mode) pair.
func SaveRecord(rec Record) (bool, error) {
	path, err := HistoryPath()
	if err != nil {
		return false, err
	}
	return SaveRecordTo(path, rec)
}

// SaveRecordTo appends rec to path and reports whether it beat the previous
// personal best for its (Language, Mode) pair.
func SaveRecordTo(path string, rec Record) (bool, error) {
	if rec.Timestamp.IsZero() {
		rec.Timestamp = time.Now()
	}

	records := LoadFrom(path)
	prevBest := BestFor(records, rec.Language, rec.Mode)
	isNewBest := prevBest == nil || rec.WPM > prevBest.WPM

	records = append(records, rec)

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return isNewBest, err
	}
	data, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return isNewBest, err
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return isNewBest, err
	}
	return isNewBest, nil
}

// BestFor returns the highest-WPM record matching language and mode, or nil if none.
func BestFor(records []Record, language, mode string) *Record {
	var best *Record
	for i := range records {
		r := &records[i]
		if r.Language == language && r.Mode == mode {
			if best == nil || r.WPM > best.WPM {
				best = r
			}
		}
	}
	return best
}

// Summarize computes aggregate stats and returns up to recentLimit newest entries.
func Summarize(records []Record, recentLimit int) Summary {
	s := Summary{
		TotalTests: len(records),
	}
	if len(records) == 0 {
		return s
	}

	var sumWPM float64
	var best *Record
	for i := range records {
		r := &records[i]
		sumWPM += r.WPM
		if best == nil || r.WPM > best.WPM {
			best = r
		}
	}
	s.AverageWPM = sumWPM / float64(len(records))
	if best != nil {
		bestCopy := *best
		s.OverallBest = &bestCopy
	}

	if recentLimit <= 0 {
		recentLimit = 5
	}
	for i := len(records) - 1; i >= 0 && len(s.Recent) < recentLimit; i-- {
		s.Recent = append(s.Recent, records[i])
	}
	return s
}
