// Package gobible loads Bible translations and looks up verses by reference.
package gobible

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"

	bible "github.com/solafide-dev/gobible/bible"
	importer "github.com/solafide-dev/gobible/importer"
)

// Errors returned by GoBible. Test for them with errors.Is.
var (
	// ErrNoBibles is returned when no translation is loaded.
	ErrNoBibles = errors.New("no bibles loaded")
	// ErrBibleNotFound is returned when a translation is not loaded.
	ErrBibleNotFound = errors.New("bible not found")
	// ErrAlreadyLoaded is returned when a translation with the same abbreviation is loaded.
	ErrAlreadyLoaded = errors.New("already loaded")
	// ErrNoAbbreviation is returned when a translation has no abbreviation.
	ErrNoAbbreviation = errors.New("bible abbreviation not found")
)

// GoBible holds the loaded translations. Its zero value is ready to use, and
// it is safe for use by several goroutines.
type GoBible struct {
	mu     sync.RWMutex
	bibles map[string]*bible.Bible
	loaded []string
}

// Load loads a translation from a file. The format is chosen by the file's
// extension (.json is Gobible JSON, .xml and .osis are OSIS). A file with any
// other extension is read as Gobible JSON.
func (g *GoBible) Load(filename string) error {
	format, ok := importer.FormatForFile(filename)
	if !ok {
		format = "gobible"
	}
	return g.LoadFormat(filename, format)
}

// Unload removes a loaded translation.
func (g *GoBible) Unload(t string) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	name, ok := g.resolve(t)
	if !ok {
		return fmt.Errorf("translation %s not found to unload: %w", t, ErrBibleNotFound)
	}
	delete(g.bibles, name)
	next := make([]string, 0, len(g.loaded))
	for _, loaded := range g.loaded {
		if loaded != name {
			next = append(next, loaded)
		}
	}
	g.loaded = next
	return nil
}

// LoadFormat loads a translation from a file in the named format. Format names
// are not case-sensitive.
func (g *GoBible) LoadFormat(filename string, format string) error {
	b, err := importer.Import(format, filename)
	if err != nil {
		return err
	}
	return g.add(b)
}

// LoadReader loads a translation in the named format from a reader, such as an
// embedded file or the body of an HTTP response.
func (g *GoBible) LoadReader(r io.Reader, format string) error {
	b, err := importer.ImportReader(format, r)
	if err != nil {
		return err
	}
	return g.add(b)
}

// LoadObject loads a translation from a bible.Bible object. The list of books
// is copied, so sorting it does not reorder the caller's object. The books
// themselves are shared with the caller.
func (g *GoBible) LoadObject(obj bible.Bible) error {
	obj.Books = append([]bible.Book(nil), obj.Books...)
	return g.add(&obj)
}

// LoadString loads a string of GoBible JSON.
func (g *GoBible) LoadString(bibleJSON string) error {
	var parsed bible.Bible
	err := json.Unmarshal([]byte(bibleJSON), &parsed)
	if err != nil {
		return err
	}

	if parsed.Version.Abbrev == "" {
		return fmt.Errorf("%w in JSON", ErrNoAbbreviation)
	}

	return g.add(&parsed)
}

// GetBibleJSON returns a loaded translation as compact GoBible JSON.
func (g *GoBible) GetBibleJSON(abbrev string) (string, error) {
	b, err := g.GetTranslation(abbrev)
	if err != nil {
		return "", err
	}

	g.mu.RLock()
	defer g.mu.RUnlock()
	bJSON, err := json.Marshal(b)
	if err != nil {
		return "", err
	}

	return string(bJSON), nil
}

// GetTranslation returns a loaded translation by its abbreviation, which is
// not case-sensitive.
func (g *GoBible) GetTranslation(t string) (*bible.Bible, error) {
	g.mu.RLock()
	defer g.mu.RUnlock()

	name, ok := g.resolve(t)
	if !ok {
		return nil, ErrBibleNotFound
	}
	return g.bibles[name], nil
}

// GetTranslations returns the abbreviations of the loaded translations, in the
// order they were loaded. The first one is the default for references.
func (g *GoBible) GetTranslations() []string {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return append([]string(nil), g.loaded...)
}

// resolve returns the abbreviation a translation is loaded under. An exact
// match wins over one that differs in case. The caller holds the lock.
func (g *GoBible) resolve(abbrev string) (string, bool) {
	if _, ok := g.bibles[abbrev]; ok {
		return abbrev, true
	}
	for _, name := range g.loaded {
		if strings.EqualFold(name, abbrev) {
			return name, true
		}
	}
	return "", false
}

func (g *GoBible) add(b *bible.Bible) error {
	if b == nil {
		return errors.New("bible is nil")
	}
	if b.Version.Abbrev == "" {
		return ErrNoAbbreviation
	}

	g.mu.Lock()
	defer g.mu.Unlock()

	if name, ok := g.resolve(b.Version.Abbrev); ok {
		return fmt.Errorf("bible of type %s %w", name, ErrAlreadyLoaded)
	}
	b.SortBooks()
	if g.bibles == nil {
		g.bibles = map[string]*bible.Bible{}
	}
	g.loaded = append(g.loaded, b.Version.Abbrev)
	g.bibles[b.Version.Abbrev] = b
	return nil
}

// NewGoBible creates a GoBible with no translations loaded.
func NewGoBible() *GoBible {
	return &GoBible{
		bibles: map[string]*bible.Bible{},
	}
}
