package assets

import "embed"

//go:embed words/*.txt
var WordsFS embed.FS

//go:embed snippets/*/*.txt
var SnippetsFS embed.FS
