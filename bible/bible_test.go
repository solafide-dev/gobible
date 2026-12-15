package bible

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLookupBook(t *testing.T) {
	tests := map[string]string{
		"Genesis":         "Genesis",
		"genesis":         "Genesis",
		"GEN":             "Genesis",
		"Gen.":            "Genesis",
		"Ezk":             "Ezekiel",
		"Psalm":           "Psalms",
		"1 Chr":           "1 Chronicles",
		"1Chr":            "1 Chronicles",
		"1 Chron":         "1 Chronicles",
		"1 Chronicles":    "1 Chronicles",
		"1Chronicles":     "1 Chronicles",
		"1 Ki":            "1 Kings",
		"2 Ki":            "2 Kings",
		"1Samuel":         "1 Samuel",
		"1Corinthians":    "1 Corinthians",
		"1 cor.":          "1 Corinthians",
		"1Peter":          "1 Peter",
		"I John":          "1 John",
		"II Kings":        "2 Kings",
		"III John":        "3 John",
		"1st Samuel":      "1 Samuel",
		"Second Timothy":  "2 Timothy",
		"3rd Jn":          "3 John",
		"Song of Songs":   "Song of Solomon",
		"Canticles":       "Song of Solomon",
		"Eccles":          "Ecclesiastes",
		"Jud":             "Jude",
		"Judg":            "Judges",
		"Revelations":     "Revelation",
		"  Song  of  Sol": "Song of Solomon",
	}
	for in, want := range tests {
		book, ok := LookupBook(in)
		if assert.True(t, ok, in) {
			assert.Equal(t, want, book.Name, in)
		}
		assert.Equal(t, want, NormalizeBookName(in), in)
		assert.True(t, BookIsValid(in), in)
		assert.Equal(t, book.BookNumber, BookNumberFromName(in), in)
	}

	for _, in := range []string{"", " ", ".", "NotABook", "4 John", "I", "Tobit"} {
		_, ok := LookupBook(in)
		assert.False(t, ok, in)
		assert.Equal(t, in, NormalizeBookName(in))
		assert.False(t, BookIsValid(in), in)
		assert.Equal(t, -1, BookNumberFromName(in), in)
	}
}

// Every book can be found by its name and by each of its abbreviations, with
// and without spaces, and no two books share a name.
func TestBooksTable(t *testing.T) {
	assert.Equal(t, 66, len(BooksTable))

	owner := map[string]string{}
	for i, book := range BooksTable {
		assert.Equal(t, i+1, book.BookNumber, book.Name)
		assert.Contains(t, []string{"OT", "NT"}, book.Testament, book.Name)
		assert.Contains(t, []string{"Law", "History", "Wisdom", "Prophets", "Gospels", "Epistles", "Apocalyptic"}, book.Genre, book.Name)

		byNumber, ok := BookByNumber(book.BookNumber)
		assert.True(t, ok)
		assert.Equal(t, book.Name, byNumber.Name)

		for _, name := range append([]string{book.Name}, book.Alts...) {
			key := strings.ToLower(strings.ReplaceAll(name, " ", ""))
			if other, ok := owner[key]; ok {
				assert.Equal(t, other, book.Name, "%q names two books", name)
			}
			owner[key] = book.Name

			assert.Equal(t, book.Name, NormalizeBookName(name), name)
			assert.Equal(t, book.Name, NormalizeBookName(strings.ReplaceAll(name, " ", "")), name)
			assert.Equal(t, book.Name, NormalizeBookName(strings.ToUpper(name)), name)
			if name[0] >= '1' && name[0] <= '3' && name[1] != ' ' {
				assert.Equal(t, book.Name, NormalizeBookName(name[:1]+" "+name[1:]), name)
			}
		}
	}

	_, ok := BookByNumber(67)
	assert.False(t, ok)
}

func sample() *Bible {
	return &Bible{
		Version: Version{Name: "Sample", Abbrev: "SMP"},
		Books: []Book{
			{Number: 44, Name: "Acts"},
			{Number: 1, Name: "Genesis", Chapters: []Chapter{
				{Number: 1, Name: "Genesis 1", Verses: []Verse{
					{Number: 1, Text: "one"}, {Number: 2, Text: "two"}, {Number: 4, Text: "four"},
				}},
			}},
		},
	}
}

func TestNilSafeGetters(t *testing.T) {
	b := sample()

	// Chains do not panic when a step is missing
	assert.Nil(t, b.GetBook("Exodus").GetChapter(1).GetVerse(1))
	assert.Nil(t, b.GetBook("Genesis").GetChapter(99).GetVerse(1))
	assert.Nil(t, b.GetBook("Genesis").GetChapter(1).GetVerse(99))
	assert.Nil(t, b.GetBook("Nope").GetChapter(1).GetVerses(1, 2))
	assert.Equal(t, 0, b.GetBook("Nope").GetChapter(1).GetVerseCount())
	assert.Equal(t, 0, b.GetBook("Nope").GetChapter(1).GetLastVerseNumber())
	assert.Equal(t, 0, b.GetBook("Nope").GetChapterCount())
	assert.Equal(t, "", b.GetBook("Nope").GetName())
	assert.Equal(t, "", b.GetBook("Nope").GetEnglishName())
	assert.Equal(t, "", b.GetBook("Nope").Testament())
	assert.Equal(t, "", b.GetBook("Nope").Genre())

	var none *Bible
	assert.Nil(t, none.GetBook("Genesis"))
}

func TestBookAndChapter(t *testing.T) {
	b := sample()

	genesis := b.GetBook("gen")
	if assert.NotNil(t, genesis) {
		assert.Equal(t, "Genesis", genesis.GetName())
		assert.Equal(t, "Genesis", genesis.GetEnglishName())
		assert.Equal(t, "OT", genesis.Testament())
		assert.Equal(t, "Law", genesis.Genre())
		assert.Equal(t, 1, genesis.GetChapterCount())
	}
	assert.Equal(t, "NT", b.GetBook("Acts").Testament())
	assert.Equal(t, "History", b.GetBook("Acts").Genre())

	chapter := genesis.GetChapter(1)
	assert.Equal(t, 3, chapter.GetVerseCount())
	assert.Equal(t, 4, chapter.GetLastVerseNumber())
	assert.Equal(t, 2, len(chapter.GetVerses(2, 4)))

	// Edits through the getters are kept
	chapter.GetVerse(1).SetText("changed")
	assert.Equal(t, "changed", b.GetBook("Genesis").GetChapter(1).GetVerse(1).Text)
	chapter.SetVerse(3, "three")
	chapter.SetVerse(2, "TWO")
	chapter.SetTitle("Title")
	assert.Equal(t, 4, chapter.GetVerseCount())
	assert.Equal(t, "TWO", chapter.GetVerse(2).Text)
	assert.Equal(t, "Title", chapter.Title)

	assert.Equal(t, 2, genesis.GetChapterOrCreate(2).Number)
	assert.Equal(t, 2, genesis.GetChapterCount())
	assert.Equal(t, 1, genesis.GetChapterOrCreate(1).Number)
	assert.Equal(t, 2, genesis.GetChapterCount())

	b.SortBooks()
	assert.Equal(t, "Genesis", b.Books[0].Name)
	assert.Equal(t, "Sample", b.GetName())
	assert.Equal(t, "SMP", b.GetAbbrev())
}

// A book stored under a name in another language is found by its English name.
func TestGetBookByNumber(t *testing.T) {
	b := &Bible{Books: []Book{{Number: 1, Name: "Génesis"}}}
	assert.Equal(t, "Génesis", b.GetBook("Genesis").Name)
	assert.Equal(t, "Génesis", b.GetBook("Gen").Name)
	assert.Equal(t, "Génesis", b.GetBook("Génesis").Name)
	assert.Equal(t, "Genesis", b.GetBook("Gen").GetEnglishName())
}

// A book added to a partial translation does not take a canonical book's number.
func TestAddBook(t *testing.T) {
	b := &Bible{Books: []Book{{Number: 1, Name: "Genesis"}}}

	enoch := b.AddBook("Enoch")
	assert.Equal(t, 67, enoch.Number)
	assert.Equal(t, "", enoch.GetEnglishName())
	assert.Equal(t, "", enoch.Testament())
	assert.Nil(t, b.GetBook("Exodus"))
	assert.Equal(t, "Enoch", b.GetBook("Enoch").Name)

	assert.Equal(t, 68, b.AddBook("Jubilees").Number)
}

func TestSaveAndJSON(t *testing.T) {
	b := sample()

	text, err := b.ToJSON()
	assert.Nil(t, err)
	assert.Contains(t, text, `"abbrev": "SMP"`)

	assert.Nil(t, b.Save(filepath.Join(t.TempDir(), "sample.json")))
	assert.NotNil(t, b.Save(filepath.Join(t.TempDir(), "missing", "sample.json")))
}

// Footnote markers are written as "marker" and read from "marker" or the older "number".
func TestFootnoteMarkerKey(t *testing.T) {
	out, err := json.Marshal(Footnote{Marker: "a", Text: "note", Start: 3, End: 3})
	assert.Nil(t, err)
	assert.Equal(t, `{"marker":"a","text":"note","start":3,"end":3}`, string(out))

	tests := map[string]string{
		`{"marker": "a", "text": "note", "start": 3, "end": 4}`:                "a",
		`{"number": "b", "text": "note", "start": 3, "end": 4}`:                "b",
		`{"number": 7, "text": "note", "start": 3, "end": 4}`:                  "7",
		`{"marker": "a", "number": "b", "text": "note", "start": 3, "end": 4}`: "a",
		`{"number": null, "text": "note", "start": 3, "end": 4}`:               "",
		`{"text": "note", "start": 3, "end": 4}`:                               "",
	}
	for in, want := range tests {
		var note Footnote
		if assert.Nil(t, json.Unmarshal([]byte(in), &note), in) {
			assert.Equal(t, Footnote{Marker: want, Text: "note", Start: 3, End: 4}, note, in)
		}
	}

	var verse Verse
	err = json.Unmarshal([]byte(`{"number": 1, "text": "x", "footnotes": [{"number": "c", "text": "n"}]}`), &verse)
	assert.Nil(t, err)
	assert.Equal(t, "c", verse.Footnotes[0].Marker)

	assert.NotNil(t, json.Unmarshal([]byte(`{"start": "x"}`), &Footnote{}))
}
