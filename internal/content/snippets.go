package content

import (
	"fmt"
	"io/fs"
	"math/rand/v2"
	"path"
	"sort"
	"strings"

	"github.com/AbiPasundan/tikitiki/assets"
)

var snippetDirs = map[string]string{
	"go":     "snippets/go",
	"python": "snippets/python",
	"js":     "snippets/javascript",
}

// SnippetProvider selects a random multi-line code snippet from embedded assets.
type SnippetProvider struct {
	fsys fs.FS
}

// NewSnippetProvider returns a SnippetProvider backed by embedded code snippets.
func NewSnippetProvider() *SnippetProvider {
	return &SnippetProvider{fsys: assets.SnippetsFS}
}

// Generate returns a random code snippet for the requested programming language.
func (p *SnippetProvider) Generate(opts Options) (string, error) {
	norm, err := NormalizeLanguage(opts.Language)
	if err != nil {
		return "", err
	}

	snippets, err := p.List(norm)
	if err != nil {
		return "", err
	}
	if len(snippets) == 0 {
		return "", fmt.Errorf("no snippets found for %q", norm)
	}

	return snippets[rand.IntN(len(snippets))], nil
}

// List returns all available normalized snippets for a programming language.
func (p *SnippetProvider) List(lang string) ([]string, error) {
	norm, err := NormalizeLanguage(lang)
	if err != nil {
		return nil, err
	}
	dir, ok := snippetDirs[norm]
	if !ok {
		return nil, fmt.Errorf("language %q does not have code snippets", norm)
	}

	entries, err := fs.ReadDir(p.fsys, dir)
	if err != nil {
		return nil, fmt.Errorf("read snippets dir %s: %w", dir, err)
	}

	var names []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".txt") {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)

	snippets := make([]string, 0, len(names))
	for _, name := range names {
		raw, err := fs.ReadFile(p.fsys, path.Join(dir, name))
		if err != nil {
			return nil, fmt.Errorf("read snippet %s: %w", name, err)
		}
		text := strings.ReplaceAll(string(raw), "\r\n", "\n")
		text = strings.TrimRight(text, "\n\r \t")
		if text != "" {
			snippets = append(snippets, text)
		}
	}
	return snippets, nil
}
