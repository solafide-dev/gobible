package importer

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	bible "github.com/solafide-dev/gobible/bible"
	"github.com/stretchr/testify/assert"
)

func osis(body string) string {
	return `<?xml version="1.0" encoding="UTF-8"?>
<osis xmlns="http://www.bibletechnologies.net/2003/OSIS/namespace">
<osisText osisRefWork="Bible" osisIDWork="TST" xml:lang="en">
<header>
<work osisWork="TST"><title> Test Bible </title><publisher>Pub</publisher><rights>Public Domain</rights><language type="IETF">en</language></work>
<work osisWork="Bible"><title>Reference System</title></work>
</header>
` + body + `
</osisText></osis>`
}

func importOsis(t *testing.T, body string) *bible.Bible {
	t.Helper()
	b, err := ImportReader("osis", strings.NewReader(osis(body)))
	if !assert.Nil(t, err) {
		t.FailNow()
	}
	return b
}

func TestOsisHeader(t *testing.T) {
	b := importOsis(t, "")
	assert.Equal(t, bible.Version{Name: "Test Bible", Abbrev: "TST", Publisher: "Pub", Copyright: "Public Domain", Language: "en"}, b.Version)
	assert.Equal(t, 0, len(b.Books))
}

func TestOsisContainerVerses(t *testing.T) {
	b := importOsis(t, `
<div type="book" osisID="Exod"><chapter osisID="Exod.1">
  <verse osisID="Exod.1.1">Second book.</verse>
</chapter></div>
<div type="book" osisID="Gen"><chapter osisID="Gen.1">
  <verse osisID="Gen.1.1">In the   beginning
     God created.</verse>
  <verse osisID="Gen.1.2">Now the earth.</verse>
</chapter><chapter osisID="Gen.2"><verse osisID="Gen.2.1">Finished.</verse></chapter></div>`)

	// Books are ordered by number
	if assert.Equal(t, 2, len(b.Books)) {
		assert.Equal(t, "Genesis", b.Books[0].Name)
		assert.Equal(t, 1, b.Books[0].Number)
		assert.Equal(t, "Exodus", b.Books[1].Name)
	}
	genesis := b.GetBook("Genesis")
	assert.Equal(t, 2, genesis.GetChapterCount())
	assert.Equal(t, "Genesis 1", genesis.GetChapter(1).Name)
	assert.Equal(t, 2, genesis.GetChapter(1).GetVerseCount())
	// White space is collapsed
	assert.Equal(t, "In the beginning God created.", genesis.GetChapter(1).GetVerse(1).Text)
	assert.Equal(t, "Finished.", genesis.GetChapter(2).GetVerse(1).Text)
}

// Books inside a book group are found.
func TestOsisNestedBooks(t *testing.T) {
	b := importOsis(t, `
<div type="bookGroup"><title>Old Testament</title>
  <div type="book" osisID="Gen"><title type="main">Genesis</title>
    <div type="section"><chapter osisID="Gen.1"><title>The Creation</title>
      <p><verse osisID="Gen.1.1">In the beginning.</verse></p>
    </chapter></div>
  </div>
</div>`)

	assert.Equal(t, 1, len(b.Books))
	assert.Equal(t, "In the beginning.", b.GetBook("Genesis").GetChapter(1).GetVerse(1).Text)
}

// The words of inline elements are kept, notes become footnotes, and titles are left out.
func TestOsisInlineElements(t *testing.T) {
	b := importOsis(t, `
<div type="book" osisID="Gen"><chapter osisID="Gen.1">
  <verse osisID="Gen.1.1">In the <transChange type="added">beginning</transChange> <divineName>God</divineName><note n="a" type="translation">Hebrew <hi>Elohim</hi></note> created<title>Heading</title>, <q who="God">Let there be light</q>.</verse>
  <verse osisID="Gen.1.2"><l>First line,</l><l>second line.</l><note>  </note></verse>
</chapter></div>`)

	chapter := b.GetBook("Genesis").GetChapter(1)
	verse := chapter.GetVerse(1)
	assert.Equal(t, "In the beginning God created, Let there be light.", verse.Text)
	if assert.Equal(t, 1, len(verse.Footnotes)) {
		note := verse.Footnotes[0]
		assert.Equal(t, "a", note.Marker)
		assert.Equal(t, "Hebrew Elohim", note.Text)
		assert.Equal(t, len("In the beginning God"), note.Start)
		assert.Equal(t, note.Start, note.End)
	}

	// Lines are separated by a space, and an empty note is dropped
	assert.Equal(t, "First line, second line.", chapter.GetVerse(2).Text)
	assert.Equal(t, 0, len(chapter.GetVerse(2).Footnotes))
}

func TestOsisMilestoneVerses(t *testing.T) {
	b := importOsis(t, `
<div type="book" osisID="Gen">
<chapter sID="Gen.1" osisID="Gen.1"/>
<p><verse sID="Gen.1.1" osisID="Gen.1.1"/>In the beginning<note>a note</note> God created.<verse eID="Gen.1.1"/>
<verse sID="Gen.1.2" osisID="Gen.1.2"/>Now the earth</p>
<p>was formless.<verse eID="Gen.1.2"/></p>
<verse sID="Gen.1.3" osisID="Gen.1.3"/>No end marker.
<chapter eID="Gen.1"/>
<chapter sID="Gen.2" osisID="Gen.2"/>
<verse sID="Gen.2.1" osisID="Gen.2.1 Gen.2.2"/>Joined verses.<verse eID="Gen.2.1"/>
<chapter eID="Gen.2"/>
</div>`)

	genesis := b.GetBook("Genesis")
	assert.Equal(t, 2, genesis.GetChapterCount())
	chapter := genesis.GetChapter(1)
	assert.Equal(t, 3, chapter.GetVerseCount())
	assert.Equal(t, "In the beginning God created.", chapter.GetVerse(1).Text)
	if assert.Equal(t, 1, len(chapter.GetVerse(1).Footnotes)) {
		assert.Equal(t, len("In the beginning"), chapter.GetVerse(1).Footnotes[0].Start)
	}
	assert.Equal(t, "Now the earth was formless.", chapter.GetVerse(2).Text)
	assert.Equal(t, "No end marker.", chapter.GetVerse(3).Text)
	assert.Nil(t, chapter.GetVerse(0))

	// A verse element that covers two verses is stored under the first
	assert.Equal(t, 1, genesis.GetChapter(2).GetVerseCount())
	assert.Equal(t, "Joined verses.", genesis.GetChapter(2).GetVerse(1).Text)
}

// A verse written in two pieces is joined.
func TestOsisSplitVerse(t *testing.T) {
	b := importOsis(t, `
<div type="book" osisID="Ps"><chapter osisID="Ps.1">
  <verse osisID="Ps.1.1">Blessed is the man</verse>
  <verse osisID="Ps.1.1">who walks<note>n</note> not.</verse>
</chapter></div>`)

	chapter := b.GetBook("Psalms").GetChapter(1)
	assert.Equal(t, 1, chapter.GetVerseCount())
	assert.Equal(t, "Blessed is the man who walks not.", chapter.GetVerse(1).Text)
	assert.Equal(t, len("Blessed is the man who walks"), chapter.GetVerse(1).Footnotes[0].Start)
}

func TestOsisSkipsOtherBooks(t *testing.T) {
	b := importOsis(t, `
<div type="book" osisID="Tob"><chapter osisID="Tob.1"><verse osisID="Tob.1.1">Tobit.</verse></chapter></div>
<div type="book" osisID="AddEsth"><chapter osisID="AddEsth.10"><verse osisID="AddEsth.10.4!a">Odd ID.</verse></chapter></div>
<div type="book" osisID="Jude"><chapter osisID="Jude.1"><verse osisID="Jude.1.1">Jude.</verse></chapter></div>`)

	if assert.Equal(t, 1, len(b.Books)) {
		assert.Equal(t, "Jude", b.Books[0].Name)
	}
}

func TestOsisErrors(t *testing.T) {
	_, err := ImportReader("osis", strings.NewReader("<osis><osisText>"))
	assert.NotNil(t, err)

	_, err = ImportReader("osis", strings.NewReader(osis(`<verse osisID="Gen.1.x">Bad.</verse>`)))
	if assert.NotNil(t, err) {
		assert.Contains(t, err.Error(), "invalid verse osisID")
	}

	_, err = ImportReader("osis", strings.NewReader(osis(`<verse osisID="Gen.1">Bad.</verse>`)))
	assert.NotNil(t, err)

	_, err = Import("osis", "does-not-exist.xml")
	assert.NotNil(t, err)
}

func TestOsisAllBookIDs(t *testing.T) {
	ids := strings.Fields(`Gen Exod Lev Num Deut Josh Judg Ruth 1Sam 2Sam 1Kgs 2Kgs 1Chr 2Chr Ezra Neh Esth Job Ps Prov Eccl Song
		Isa Jer Lam Ezek Dan Hos Joel Amos Obad Jonah Mic Nah Hab Zeph Hag Zech Mal
		Matt Mark Luke John Acts Rom 1Cor 2Cor Gal Eph Phil Col 1Thess 2Thess 1Tim 2Tim Titus Phlm Heb Jas 1Pet 2Pet 1John 2John 3John Jude Rev`)
	assert.Equal(t, 66, len(ids))
	for i, id := range ids {
		book, ok := bible.LookupBook(id)
		if assert.True(t, ok, id) {
			assert.Equal(t, i+1, book.BookNumber, id)
		}
	}
}

func TestGoBibleImporter(t *testing.T) {
	text := `{"version": {"name": "My Bible", "abbrev": "MYB"}, "books": [
		{"number": 2, "name": "Exodus", "chapters": []},
		{"number": 1, "name": "Genesis", "chapters": [{"number": 1, "name": "Genesis 1", "verses": [{"number": 1, "text": "x"}]}]}]}`

	b, err := ImportReader("gobible", strings.NewReader(text))
	if assert.Nil(t, err) {
		assert.Equal(t, "MYB", b.Version.Abbrev)
		assert.Equal(t, "Genesis", b.Books[0].Name)
	}

	file := filepath.Join(t.TempDir(), "my.json")
	assert.Nil(t, os.WriteFile(file, []byte(text), 0644))
	b, err = Import("GoBible", file)
	if assert.Nil(t, err) {
		assert.Equal(t, "x", b.GetBook("Genesis").GetChapter(1).GetVerse(1).Text)
	}

	_, err = ImportReader("gobible", strings.NewReader("{"))
	assert.NotNil(t, err)
	_, err = Import("gobible", "does-not-exist.json")
	assert.NotNil(t, err)
}

type fileOnly struct{}

func (f *fileOnly) Import(filename string) (*bible.Bible, error) {
	return &bible.Bible{Version: bible.Version{Abbrev: "FILE"}}, nil
}

func TestRegistry(t *testing.T) {
	assert.Equal(t, []string{"gobible", "osis"}, GetImporterNames())

	RegisterImporter("FileOnly", func() Importer { return &fileOnly{} })
	RegisterExtension("FO", "FileOnly")
	defer func() {
		mu.Lock()
		delete(importers, "fileonly")
		delete(extensions, ".fo")
		mu.Unlock()
	}()

	assert.Equal(t, []string{"fileonly", "gobible", "osis"}, GetImporterNames())
	assert.NotNil(t, GetImporter("FILEONLY"))
	assert.Nil(t, GetImporter("nope"))

	b, err := Import("fileonly", "anything")
	if assert.Nil(t, err) {
		assert.Equal(t, "FILE", b.Version.Abbrev)
	}

	// An importer without ImportReader cannot read from a reader
	_, err = ImportReader("fileonly", strings.NewReader(""))
	if assert.NotNil(t, err) {
		assert.Contains(t, err.Error(), "cannot be read from a reader")
	}

	_, err = Import("nope", "anything")
	if assert.NotNil(t, err) {
		assert.Contains(t, err.Error(), "invalid format")
	}
	_, err = ImportReader("nope", strings.NewReader(""))
	if assert.NotNil(t, err) {
		assert.Contains(t, err.Error(), "invalid format")
	}

	for file, want := range map[string]string{"a.json": "gobible", "A.JSON": "gobible", "dir/web.xml": "osis", "web.osis": "osis", "x.fo": "fileonly"} {
		format, ok := FormatForFile(file)
		assert.True(t, ok, file)
		assert.Equal(t, want, format, file)
	}
	_, ok := FormatForFile("bible.txt")
	assert.False(t, ok)
	_, ok = FormatForFile("bible")
	assert.False(t, ok)
}
