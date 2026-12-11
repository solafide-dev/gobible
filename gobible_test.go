package gobible

import (
	"testing"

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
