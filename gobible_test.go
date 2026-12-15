package gobible

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"

	bible "github.com/solafide-dev/gobible/bible"
	"github.com/stretchr/testify/assert"
)

func TestLoad(t *testing.T) {
	g := NewGoBible()
	err := g.Load("data/KJV.json")
	assert.Nil(t, err)
}

func TestLoadFormat(t *testing.T) {
	g := NewGoBible()
	err := g.LoadFormat("data/WEB.xml", "osis")
	assert.Nil(t, err)

	// Load a fake format
	err = g.LoadFormat("data/WEB.xml", "random")
	if assert.NotNil(t, err) {
		assert.Contains(t, err.Error(), "invalid format")
	}

	// Try loading OSIS as gobible
	err = g.LoadFormat("data/WEB.xml", "gobible")
	if assert.NotNil(t, err) {
		assert.Contains(t, err.Error(), "invalid character")
	}
}

func TestLoadString(t *testing.T) {
	g := NewGoBible()
	err := g.LoadString(`{"version": {"name": "Legacy Standard Bible", "abbrev": "LSB"}, "books": []}`)
	assert.Nil(t, err)
}

func TestGetBibleJSON(t *testing.T) {
	g := NewGoBible()
	err := g.LoadFormat("data/WEB.xml", "osis")
	assert.Nil(t, err)

	// Convert WEB to a string
	bJSON, err := g.GetBibleJSON("WEB")
	assert.Nil(t, err)
	assert.NotEmpty(t, bJSON)

	// Load the string back into gobible
	// This should generate an "already loaded" error
	err = g.LoadString(bJSON)
	if assert.NotNil(t, err) {
		assert.Contains(t, err.Error(), "already loaded")
	}

	// Unload WEB so we can try again
	err = g.Unload("WEB")
	assert.Nil(t, err)

	// Unload WEB against to cover the error case
	err = g.Unload("WEB")
	if assert.NotNil(t, err) {
		assert.Contains(t, err.Error(), "not found")
	}

	// Load the string back into gobible
	err = g.LoadString(bJSON)
	assert.Nil(t, err)
}

func TestDoubleLoad(t *testing.T) {
	b := NewGoBible()
	err := b.Load("data/KJV.json")
	assert.Nil(t, err)

	// load it again for the error case
	err = b.Load("data/KJV.json")
	if assert.NotNil(t, err) {
		assert.Contains(t, err.Error(), "already loaded")
	}
}

func TestUnloadDropsTranslation(t *testing.T) {
	g := NewGoBible()
	assert.Nil(t, g.LoadFormat("data/WEB.xml", "osis"))
	assert.Nil(t, g.Load("data/KJV.json"))

	assert.Nil(t, g.Unload("WEB"))
	assert.Equal(t, []string{"KJV"}, g.GetTranslations())

	refs, err := g.ParseReference("Genesis 1:1")
	assert.Nil(t, err)
	assert.Equal(t, "KJV", refs[0].Translation)
}

func TestVerseEditPersists(t *testing.T) {
	g := NewGoBible()
	assert.Nil(t, g.Load("data/KJV.json"))

	kjv, err := g.GetTranslation("KJV")
	assert.Nil(t, err)
	assert.Equal(t, "Genesis", kjv.Books[0].Name)

	verse := kjv.GetBook("Genesis").GetChapter(1).GetVerse(1)
	verse.Text = "CHANGED"
	again := kjv.GetBook("Genesis").GetChapter(1).GetVerse(1)
	assert.Equal(t, "CHANGED", again.Text)
}

func TestWEBImportComplete(t *testing.T) {
	g := NewGoBible()
	assert.Nil(t, g.LoadFormat("data/WEB.xml", "osis"))

	web, err := g.GetTranslation("WEB")
	assert.Nil(t, err)
	assert.Equal(t, 66, len(web.Books))
	assert.Equal(t, "Genesis", web.Books[0].Name)
	assert.Equal(t, "en", web.Version.Language)
	assert.NotEmpty(t, web.Version.Publisher)
	assert.NotEmpty(t, web.Version.Copyright)

	for _, name := range []string{"1 Samuel", "2 Samuel", "1 Kings", "2 Kings", "Ecclesiastes", "Philemon"} {
		book := web.GetBook(name)
		if assert.NotNil(t, book, name) {
			assert.NotNil(t, book.GetChapter(1).GetVerse(1), name)
		}
	}
}

func TestJSONErrors(t *testing.T) {
	b := NewGoBible()
	err := b.LoadString(`{"version": {"name": "Legacy Standard Bible", "abbrev": "LSB"}, "books": []`)
	if assert.NotNil(t, err) {
		assert.Contains(t, err.Error(), "unexpected end of JSON input")
	}

	err = b.LoadString(`{"version": {"name": "Legacy Standard Bible"}, "books": []}`)
	if assert.NotNil(t, err) {
		assert.Contains(t, err.Error(), "bible abbreviation not found in JSON")
	}

	err = b.LoadString(`{"version": {"name": "Legacy Standard Bible", "abbrev": "LSB"}, "books": []}`)
	assert.Nil(t, err)

	_, err = b.GetBibleJSON("WEB")
	if assert.NotNil(t, err) {
		assert.Contains(t, err.Error(), "bible not found")
	}
}

func TestLoadByExtension(t *testing.T) {
	g := NewGoBible()
	assert.Nil(t, g.Load("data/WEB.xml"))
	assert.Nil(t, g.Load("data/KJV.json"))
	assert.Equal(t, []string{"WEB", "KJV"}, g.GetTranslations())

	// Format names are not case-sensitive
	assert.Nil(t, g.Unload("WEB"))
	assert.Nil(t, g.LoadFormat("data/WEB.xml", "OSIS"))
}

func TestLoadReader(t *testing.T) {
	g := NewGoBible()

	file, err := os.Open("data/WEB.xml")
	assert.Nil(t, err)
	defer file.Close()
	assert.Nil(t, g.LoadReader(file, "osis"))

	err = g.LoadReader(strings.NewReader(`{"version": {"name": "My Bible", "abbrev": "MYB"}, "books": []}`), "gobible")
	assert.Nil(t, err)
	assert.Equal(t, []string{"WEB", "MYB"}, g.GetTranslations())

	err = g.LoadReader(strings.NewReader("{}"), "random")
	if assert.NotNil(t, err) {
		assert.Contains(t, err.Error(), "invalid format")
	}
}

func TestZeroValue(t *testing.T) {
	var g GoBible
	assert.Equal(t, 0, len(g.GetTranslations()))
	assert.Nil(t, g.Load("data/KJV.json"))
	assert.Equal(t, []string{"KJV"}, g.GetTranslations())
}

func TestAbbreviationRequired(t *testing.T) {
	g := NewGoBible()

	assert.ErrorIs(t, g.LoadObject(bible.Bible{}), ErrNoAbbreviation)
	assert.ErrorIs(t, g.LoadString(`{"version": {"name": "n"}, "books": []}`), ErrNoAbbreviation)
	assert.ErrorIs(t, g.LoadReader(strings.NewReader(`{"version": {"name": "n"}, "books": []}`), "gobible"), ErrNoAbbreviation)
	assert.Equal(t, 0, len(g.GetTranslations()))
}

func TestAbbreviationCase(t *testing.T) {
	g := NewGoBible()
	assert.Nil(t, g.Load("data/KJV.json"))

	kjv, err := g.GetTranslation("kjv")
	assert.Nil(t, err)
	assert.Equal(t, "KJV", kjv.GetAbbrev())

	_, err = g.GetBibleJSON("Kjv")
	assert.Nil(t, err)

	// The same abbreviation in another case is the same translation
	err = g.LoadString(`{"version": {"name": "Other", "abbrev": "kjv"}, "books": []}`)
	assert.ErrorIs(t, err, ErrAlreadyLoaded)

	_, err = g.GetTranslation("ESV")
	assert.ErrorIs(t, err, ErrBibleNotFound)

	assert.Nil(t, g.Unload("kjv"))
	assert.Equal(t, 0, len(g.GetTranslations()))
	assert.ErrorIs(t, g.Unload("kjv"), ErrBibleNotFound)
}

func TestLoadObjectKeepsCallerOrder(t *testing.T) {
	src := bible.Bible{
		Version: bible.Version{Abbrev: "S"},
		Books:   []bible.Book{{Number: 2, Name: "Exodus"}, {Number: 1, Name: "Genesis"}},
	}
	g := NewGoBible()
	assert.Nil(t, g.LoadObject(src))
	assert.Equal(t, "Exodus", src.Books[0].Name)

	loaded, err := g.GetTranslation("S")
	assert.Nil(t, err)
	assert.Equal(t, "Genesis", loaded.Books[0].Name)
}

func TestGetTranslationsIsACopy(t *testing.T) {
	g := NewGoBible()
	assert.Nil(t, g.Load("data/KJV.json"))

	names := g.GetTranslations()
	names[0] = "CHANGED"
	assert.Equal(t, []string{"KJV"}, g.GetTranslations())
}

func TestConcurrentUse(t *testing.T) {
	g := NewGoBible()
	assert.Nil(t, g.Load("data/KJV.json"))

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			abbrev := fmt.Sprintf("T%d", i)
			assert.Nil(t, g.LoadString(`{"version": {"name": "n", "abbrev": "`+abbrev+`"}, "books": []}`))
			_, err := g.ParseReference("John 3:16")
			assert.Nil(t, err)
			g.GetTranslations()
			assert.Nil(t, g.Unload(abbrev))
		}(i)
	}
	wg.Wait()
	assert.Equal(t, []string{"KJV"}, g.GetTranslations())
}
