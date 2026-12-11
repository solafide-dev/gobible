package gobible

import (
	"encoding/json"
	"errors"

	bible "github.com/solafide-dev/gobible/bible"
	importer "github.com/solafide-dev/gobible/importer"
)

type GoBible struct {
	bibles map[string]*bible.Bible
	loaded []string
}

// Load a translation into the GoBible struct in GoBible format
func (g *GoBible) Load(filename string) error {
	return g.load(filename, "gobible")
}

func (g *GoBible) Unload(t string) error {
	if _, ok := g.bibles[t]; !ok {
		return errors.New("translation " + t + " not found to unload")
	}
	delete(g.bibles, t)
	next := make([]string, 0, len(g.loaded))
	for _, name := range g.loaded {
		if name != t {
			next = append(next, name)
		}
	}
	g.loaded = next
	return nil
}

// Load a translation into the GoBible struct in an alternative supported format
func (g *GoBible) LoadFormat(filename string, format string) error {
	return g.load(filename, format)
}

// Load a translation into the GoBible struct from a bible.Bible object
func (g *GoBible) LoadObject(obj bible.Bible) error {
	return g.add(&obj)
}

// Load a string containing a GoBible JSON string
func (g *GoBible) LoadString(bibleJSON string) error {
	var parsed bible.Bible
	err := json.Unmarshal([]byte(bibleJSON), &parsed)
	if err != nil {
		return err
	}

	if parsed.Version.Abbrev == "" {
		return errors.New("bible abbreviation not found in JSON")
	}

	return g.add(&parsed)
}

func (g *GoBible) GetBibleJSON(abbrev string) (string, error) {
	b, ok := g.bibles[abbrev]
	if !ok {
		return "", errors.New("bible not found")
	}

	bJSON, err := json.Marshal(b)
	if err != nil {
		return "", err
	}

	return string(bJSON), nil
}

func (g *GoBible) GetTranslation(t string) (*bible.Bible, error) {
	if _, ok := g.bibles[t]; !ok {
		return nil, errors.New("bible not found")
	}

	return g.bibles[t], nil
}

func (g *GoBible) GetTranslations() []string {
	return g.loaded
}

// internal load function using the importer package
func (g *GoBible) load(filename string, format string) error {
	formats := importer.GetImporterNames()
	for _, f := range formats {
		if f == format {
			// load the bible
			b, err := importer.Import(format, filename)
			if err != nil {
				return err
			}
			return g.add(b)
		}
	}
	return errors.New("invalid format " + format)
}

func (g *GoBible) add(b *bible.Bible) error {
	if b == nil {
		return errors.New("bible is nil")
	}
	if _, ok := g.bibles[b.Version.Abbrev]; ok {
		return errors.New("bible of type " + b.Version.Abbrev + " already loaded")
	}
	b.SortBooks()
	g.loaded = append(g.loaded, b.Version.Abbrev)
	g.bibles[b.Version.Abbrev] = b
	return nil
}

// Create an empty Bible
func NewGoBible() *GoBible {
	return &GoBible{
		bibles: map[string]*bible.Bible{},
	}
}
