package importer

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	bible "github.com/solafide-dev/gobible/bible"
)

// Importer reads a file in one format and returns it as a Bible.
type Importer interface {
	Import(string) (*bible.Bible, error)
}

// ReaderImporter is an Importer that can also read from an io.Reader, which
// lets a translation come from an embedded file, a network response, or memory.
type ReaderImporter interface {
	Importer
	ImportReader(io.Reader) (*bible.Bible, error)
}

type ImporterFactory func() Importer

var (
	mu        sync.RWMutex
	importers = map[string]ImporterFactory{}
	// extensions maps a file extension, in lower case with its dot, to a format name
	extensions = map[string]string{}
)

// RegisterImporter makes an importer available under a format name. Format
// names are not case-sensitive. Registering a name again replaces the importer.
func RegisterImporter(name string, factory ImporterFactory) {
	mu.Lock()
	defer mu.Unlock()
	importers[strings.ToLower(name)] = factory
}

// RegisterExtension associates a file extension (such as ".xml") with a format
// name, so that files with that extension are loaded with that format when no
// format is given.
func RegisterExtension(extension, name string) {
	if !strings.HasPrefix(extension, ".") {
		extension = "." + extension
	}
	mu.Lock()
	defer mu.Unlock()
	extensions[strings.ToLower(extension)] = strings.ToLower(name)
}

// FormatForFile returns the format name registered for a file's extension.
func FormatForFile(filename string) (string, bool) {
	mu.RLock()
	defer mu.RUnlock()
	name, ok := extensions[strings.ToLower(filepath.Ext(filename))]
	return name, ok
}

// GetImporter returns a new importer for a format name, or nil when the format
// is not registered.
func GetImporter(name string) Importer {
	mu.RLock()
	factory, ok := importers[strings.ToLower(name)]
	mu.RUnlock()
	if !ok {
		return nil
	}
	return factory()
}

// GetImporterNames returns the registered format names in alphabetical order.
func GetImporterNames() []string {
	mu.RLock()
	defer mu.RUnlock()
	names := []string{}
	for name := range importers {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// Import reads a file in the named format.
func Import(name, file string) (*bible.Bible, error) {
	importer := GetImporter(name)
	if importer == nil {
		return nil, errors.New("invalid format " + name)
	}
	return importer.Import(file)
}

// ImportReader reads a Bible in the named format from a reader. It returns an
// error when the format's importer can only read files.
func ImportReader(name string, r io.Reader) (*bible.Bible, error) {
	importer := GetImporter(name)
	if importer == nil {
		return nil, errors.New("invalid format " + name)
	}
	readerImporter, ok := importer.(ReaderImporter)
	if !ok {
		return nil, errors.New("format " + name + " cannot be read from a reader")
	}
	return readerImporter.ImportReader(r)
}

// importFile opens a file and passes it to an importer's reader.
func importFile(filename string, read func(io.Reader) (*bible.Bible, error)) (*bible.Bible, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return read(file)
}

func init() {
	RegisterImporter("osis", NewOsisImporter)
	RegisterImporter("gobible", NewGoBibleImporter)
	RegisterExtension(".json", "gobible")
	RegisterExtension(".xml", "osis")
	RegisterExtension(".osis", "osis")
}
