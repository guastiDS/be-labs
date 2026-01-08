package embeds

import "embed"

//go:embed *
var embeds embed.FS

func ReadFile(name string) ([]byte, error) {
	return embeds.ReadFile(name)
}
