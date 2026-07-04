package content

import (
	"fmt"
	"io/fs"
	"math/rand/v2"
	"strings"

	"github.com/AbiPasundan/tikitiki/assets"
)

var wordFiles = map[string]string{
	"en": "words/english.txt",
	"id": "words/indonesian.txt",
}

// WordProvider generates random space-separated words from embedded word lists.
type WordProvider struct {
	fsys fs.FS
}

// NewWordProvider returns a WordProvider backed by the embedded assets.
func NewWordProvider() *WordProvider {
	return &WordProvider{fsys: assets.WordsFS}
}

// Generate returns opts.Count random words joined by spaces.
func (p *WordProvider) Generate(opts Options) (string, error) {
	norm, err := NormalizeLanguage(opts.Language)
	if err != nil {
		return "", err
	}
	filePath, ok := wordFiles[norm]
	if !ok {
		return "", fmt.Errorf("language %q is not a word-list language", norm)
	}

	words, err := loadWordList(p.fsys, filePath)
	if err != nil {
		return "", err
	}
	if len(words) == 0 {
		return "", fmt.Errorf("word list for %q is empty", norm)
	}

	count := opts.Count
	if count <= 0 {
		count = 25
	}

	out := make([]string, count)
	prevIdx := -1
	for i := 0; i < count; i++ {
		idx := rand.IntN(len(words))
		if len(words) > 1 && idx == prevIdx {
			idx = (idx + 1 + rand.IntN(len(words)-1)) % len(words)
		}
		prevIdx = idx
		out[i] = words[idx]
	}

	return strings.Join(out, " "), nil
}

func loadWordList(fsys fs.FS, path string) ([]string, error) {
	raw, err := fs.ReadFile(fsys, path)
	if err != nil {
		return nil, fmt.Errorf("read word list %s: %w", path, err)
	}

	lines := strings.Split(string(raw), "\n")
	words := make([]string, 0, len(lines))
	for _, line := range lines {
		w := strings.TrimSpace(line)
		if w != "" {
			words = append(words, w)
		}
	}
	return words, nil
}
