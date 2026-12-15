package importer

import (
	"encoding/json"
	"io"

	bible "github.com/solafide-dev/gobible/bible"
)

// GoBible imports the Gobible JSON format.
type GoBible struct {
}

// Import reads a Gobible JSON file.
func (g *GoBible) Import(filename string) (*bible.Bible, error) {
	return importFile(filename, g.ImportReader)
}

// ImportReader reads Gobible JSON from a reader.
func (g *GoBible) ImportReader(r io.Reader) (*bible.Bible, error) {
	b := bible.Bible{}

	err := json.NewDecoder(r).Decode(&b)
	if err != nil {
		return nil, err
	}

	b.SortBooks()
	return &b, nil
}

func NewGoBibleImporter() Importer {
	return &GoBible{}
}
