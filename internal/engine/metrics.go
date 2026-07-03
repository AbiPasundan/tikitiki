package engine

import "time"

// Metrics summarizes typing performance for a session.
type Metrics struct {
	WPM             float64
	RawWPM          float64
	Accuracy        float64
	CorrectChars    int
	TotalKeystrokes int
	CurrentErrors   int
	TotalErrors     int
	Elapsed         time.Duration
}

// ComputeMetrics calculates WPM, RawWPM, and Accuracy from the session state.
// Formulas:
//   - WPM = (correctChars / 5) / minutes
//   - RawWPM = (totalKeystrokes / 5) / minutes
//   - Accuracy = (totalKeystrokes - totalErrors) / totalKeystrokes * 100
func ComputeMetrics(s *Session) Metrics {
	if s == nil {
		return Metrics{}
	}

	elapsed := s.Elapsed()
	correct := s.CorrectChars()
	totalTyped := s.TotalKeystrokes
	currentErrs := s.CurrentErrors()

	var wpm, rawWPM, accuracy float64

	minutes := elapsed.Minutes()
	if minutes > 0 {
		wpm = (float64(correct) / 5.0) / minutes
		rawWPM = (float64(totalTyped) / 5.0) / minutes
	}

	if totalTyped > 0 {
		goodKeystrokes := totalTyped - s.TotalErrors
		if goodKeystrokes < 0 {
			goodKeystrokes = 0
		}
		accuracy = (float64(goodKeystrokes) / float64(totalTyped)) * 100.0
	}

	return Metrics{
		WPM:             wpm,
		RawWPM:          rawWPM,
		Accuracy:        accuracy,
		CorrectChars:    correct,
		TotalKeystrokes: totalTyped,
		CurrentErrors:   currentErrs,
		TotalErrors:     s.TotalErrors,
		Elapsed:         elapsed,
	}
}
