# Go Bible

[![Test](https://github.com/solafide-dev/gobible/actions/workflows/go.yml/badge.svg)](https://github.com/solafide-dev/gobible/actions/workflows/go.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/solafide-dev/gobible.svg)](https://pkg.go.dev/github.com/solafide-dev/gobible)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Gobible is a library for interacting with the Bible in Go. It can:

- load one or more translations from Gobible JSON or OSIS XML, from a file, a string, or any reader
- look up books, chapters, and verses
- resolve references such as `1 Cor 1:2-2:5 KJV`, `John 3`, or `John 3:16,18` to verses
- search the text of a translation
- edit a translation and save it as Gobible JSON
- convert other formats to Gobible JSON
- accept your own importers for further formats

## Contents

- [Installation](#installation)
- [Quick Start](#quick-start)
- [Bible Formats](#bible-formats)
- [Usage](#usage)
  - [Loading Translations](#loading-translations)
  - [Interacting with Individual Translations](#interacting-with-individual-translations)
  - [Interacting by Reference](#interacting-by-reference)
  - [Searching](#searching)
  - [Book Names](#book-names)
  - [Editing and Saving](#editing-and-saving)
  - [Converting Between Formats](#converting-between-formats)
  - [Custom Importers](#custom-importers)
- [Gobible JSON Format](#gobible-json-format)
- [Limitations](#limitations)
- [Development](#development)
- [License](#license)

## Installation

```sh
go get github.com/solafide-dev/gobible
```

Gobible requires Go 1.21 or later.

The module has three packages:

| Package | Import path | Purpose |
| --- | --- | --- |
| `gobible` | `github.com/solafide-dev/gobible` | Loads translations, parses references, and searches |
| `bible` | `github.com/solafide-dev/gobible/bible` | The data structures (`Bible`, `Book`, `Chapter`, `Verse`) and book name helpers |
| `importer` | `github.com/solafide-dev/gobible/importer` | The format importers and the importer registry |

## Quick Start

```go
package main

import (
	"fmt"
	"log"

	"github.com/solafide-dev/gobible"
)

func main() {
	b := gobible.NewGoBible()

	if err := b.Load("data/KJV.json"); err != nil {
		log.Fatal(err)
	}

	refs, err := b.ParseReference("John 3:16-17")
	if err != nil {
		log.Fatal(err)
	}
	for _, r := range refs {
		fmt.Printf("%s %d:%d (%s) %s\n", r.Book, r.Chapter, r.Verse, r.Translation, r.VerseRef.Text)
	}
}
```

Bible files are not compiled into the package, so your program needs its own copy of each translation it loads. The two files in [`data/`](data) are a good starting point. To ship a translation inside your program, embed it and use [`LoadReader`](#loading-translations).

## Bible Formats

Gobible reads and writes a JSON format, and it can import other formats into that structure.

### Supported Formats

| Format | Format name | File extensions | Read | Write | Example |
| --- | --- | --- | --- | --- | --- |
| Gobible JSON | `gobible` | `.json` | Yes | Yes | [KJV.json](https://raw.githubusercontent.com/solafide-dev/gobible/master/data/KJV.json) |
| OSIS XML | `osis` | `.xml`, `.osis` | Yes | No | [WEB.xml](https://raw.githubusercontent.com/solafide-dev/gobible/master/data/WEB.xml) |

`data/KJV.json` is the King James Version. `data/WEB.xml` is the World English Bible. Both are public domain.

Format names are not case-sensitive.

### OSIS Support

The OSIS importer reads the text of each verse and the translation's metadata.

- Verses are read in both forms OSIS allows: containers (`<verse osisID="Gen.1.1">text</verse>`) and milestones (`<verse sID="Gen.1.1" osisID="Gen.1.1"/>text<verse eID="Gen.1.1"/>`).
- Each verse is placed by its `osisID`, so books can sit at any depth, such as inside `<div type="bookGroup">`.
- The words inside inline elements such as `<q>`, `<transChange>`, `<divineName>`, and `<hi>` are kept as plain text. The markup itself is not kept.
- Each `<note>` inside a verse is stored as a [footnote](#gobible-json-format) on that verse and left out of the verse's text.
- Each `<title>` is left out.
- Runs of white space, including line breaks, become a single space.
- A verse element that covers several verses (`osisID="Gen.1.1 Gen.1.2"`) is stored under the first.
- Only the 66 books of the Protestant canon are kept. Any other book is skipped without an error.
- A verse of a kept book whose `osisID` does not end in a chapter number and a verse number stops the import with an error.

The translation's metadata comes from the OSIS `<work>` header. When there are several, the one named by the `osisIDWork` attribute of `<osisText>` is used, or else the first.

| Gobible field | OSIS source |
| --- | --- |
| `version.name` | `<title>` |
| `version.abbrev` | the `osisWork` attribute of `<work>` |
| `version.publisher` | `<publisher>` |
| `version.copyright` | `<rights>` |
| `version.language` | `<language>` |

## Usage

The examples below assume these imports:

```go
import (
	"github.com/solafide-dev/gobible"
	"github.com/solafide-dev/gobible/bible"
	"github.com/solafide-dev/gobible/importer"
)
```

### Loading Translations

```go
// Initialize an empty GoBible object
b := gobible.NewGoBible()

// Load a file. The format is chosen by the file's extension.
err := b.Load("KJV.json")
err = b.Load("WEB.xml")

// Load a file in a named format
err = b.LoadFormat("web-bible.txt", "osis")

// Load from any io.Reader
err = b.LoadReader(reader, "gobible")

// Load a string of GoBible JSON
err = b.LoadString(`{"version": {"name": "My Bible", "abbrev": "MYB"}, "books": []}`)

// Load a bible.Bible you built or fetched yourself
err = b.LoadObject(bible.Bible{Version: bible.Version{Name: "Other Bible", Abbrev: "OTH"}})
```

| Method | Purpose |
| --- | --- |
| `Load(filename)` | Loads a file, choosing the format by its extension. A file with an extension that is not registered is read as Gobible JSON |
| `LoadFormat(filename, format)` | Loads a file in the named format |
| `LoadReader(reader, format)` | Loads from an `io.Reader` in the named format |
| `LoadString(json)` | Loads Gobible JSON held in a string |
| `LoadObject(bible)` | Loads a `bible.Bible` value |
| `Unload(abbrev)` | Removes a loaded translation |
| `GetTranslations()` | Returns the abbreviations of the loaded translations, in load order |
| `GetTranslation(abbrev)` | Returns the `*bible.Bible` for one translation |
| `GetBibleJSON(abbrev)` | Returns one translation as compact Gobible JSON |

`LoadReader` lets a translation come from anywhere, such as a file embedded in your program:

```go
//go:embed KJV.json
var kjvFile embed.FS

file, err := kjvFile.Open("KJV.json")
if err != nil {
	panic(err)
}
defer file.Close()
err = b.LoadReader(file, "gobible")
```

Things to know:

- A translation is identified by its abbreviation (`version.abbrev`), such as `KJV`. Every translation must have one: loading a translation without an abbreviation returns `ErrNoAbbreviation`.
- Abbreviations are not case-sensitive. `GetTranslation("kjv")` returns the KJV.
- Loading a second translation with the same abbreviation returns `ErrAlreadyLoaded`. Call `Unload` first to replace one.
- Asking for a translation that is not loaded returns `ErrBibleNotFound`.
- Books are sorted by book number when a translation is loaded.
- The first translation loaded is the default for [references](#interacting-by-reference) and [searches](#searching). If it is unloaded, the next one loaded becomes the default.
- The zero value of `GoBible` is ready to use, so `var b gobible.GoBible` works as well as `NewGoBible()`.
- A `GoBible` can be used from several goroutines at once. Editing the `bible.Bible` of a loaded translation while other goroutines read it is not protected.

### Interacting with Individual Translations

```go
kjv, err := b.GetTranslation("KJV")
if err != nil {
	panic(err)
}

verse := kjv.GetBook("Genesis").GetChapter(1).GetVerse(1)
if verse == nil {
	panic("verse not found")
}
fmt.Println("Genesis 1:1 - " + verse.Text)
// Genesis 1:1 - In the beginning God created the heaven and the earth.
```

`GetBook`, `GetChapter`, and `GetVerse` return `nil` when nothing matches. They can be chained safely: if the book or the chapter is missing, the chain returns `nil` and does not panic. Check the final result before using it.

| Method | Returns |
| --- | --- |
| `Bible.GetName()` | The translation's name, such as `King James Version` |
| `Bible.GetAbbrev()` | The translation's abbreviation, such as `KJV` |
| `Bible.GetBook(name)` | A `*Book`, or `nil` |
| `Book.GetName()` | The book's name as stored in the translation |
| `Book.GetEnglishName()` | The English name for the book's number |
| `Book.Testament()` | `OT` or `NT` |
| `Book.Genre()` | `Law`, `History`, `Wisdom`, `Prophets`, `Gospels`, `Epistles`, or `Apocalyptic` |
| `Book.GetChapter(number)` | A `*Chapter`, or `nil` |
| `Book.GetChapterCount()` | The number of chapters stored in the book |
| `Chapter.GetVerse(number)` | A `*Verse`, or `nil` |
| `Chapter.GetVerses(start, end)` | Copies of the verses numbered from `start` to `end`, inclusive |
| `Chapter.GetVerseCount()` | The number of verses stored in the chapter |
| `Chapter.GetLastVerseNumber()` | The highest verse number in the chapter |

`GetEnglishName`, `Testament`, and `Genre` return `""` for a book whose number is outside 1 to 66.

`GetVerseCount` and `GetLastVerseNumber` differ when a translation leaves out a verse. A chapter that holds verses 1 to 20 and 22 to 27 has a count of 26 and a last verse number of 27.

`GetBook` accepts any name or abbreviation described under [Book Names](#book-names). It looks first for a book stored under that name. If none matches, it returns the book with that book's number, so `GetBook("Genesis")` finds book 1 in a translation that stores its book names in another language.

`GetBook`, `GetChapter`, and `GetVerse` return pointers into the loaded translation, so changes made through them are kept. `GetVerses` returns copies.

### Interacting by Reference

`ParseReference` turns a reference into one `Reference` per verse.

```go
refs, err := b.ParseReference("Gen 1:31-2:1 WEB")
if err != nil {
	panic(err)
}
for _, r := range refs {
	fmt.Printf("%s %d:%d %s\n", r.Book, r.Chapter, r.Verse, r.VerseRef.Text)
}
// Genesis 1:31 God saw everything that he had made, and, behold, it was very good. There was evening and there was morning, the sixth day.
// Genesis 2:1 The heavens and the earth were finished, and all the host of them.
```

Supported forms:

| Form | Example |
| --- | --- |
| A verse | `John 3:16` |
| A range of verses | `John 3:16-18` |
| A range of verses across chapters | `1 Cor 1:2-2:5` |
| A chapter | `John 3` |
| A range of chapters | `Gen 1-2` |
| The start of a chapter to a verse | `Gen 1-2:3` |
| A list of verses | `John 3:16,18` |
| A list of chapters | `Gen 1,3` |
| A list that mixes these | `John 3:16-18,20; 4:1` |
| A verse of a book with one chapter | `Jude 5` |
| Any of the above with a translation tag | `John 3:16-18 KJV` |

How a reference is read:

- A hyphen, an en dash (`–`), or an em dash (`—`) marks a range.
- Spaces are allowed around the separators, so `John 3:16 - 18` and `John 3:16, 18` work.
- A lone number after a comma is a verse when it follows a verse (`John 3:16,18` is verses 16 and 18) and a chapter when it follows a chapter (`Gen 1,3` is chapters 1 and 3).
- A lone number after a semicolon is always a chapter (`John 3:16;4` is John 3:16 and all of John 4).
- In a book with one chapter, a lone number is a verse: `Jude 5` is Jude 1:5 and `Jude 5-7` is Jude 1:5-7. The one exception is the chapter's own number by itself: `Jude 1` is the whole of Jude.
- The same verse can appear more than once if the reference names it more than once.

These forms are not supported and return an error:

| Form | Example |
| --- | --- |
| A whole book | `Jude` |
| A range across books | `Gen 50:26-Exod 1:1` |
| Several books in one reference | `John 3:16; Rom 3:23` |
| A period between chapter and verse | `John 3.16` |

Each `Reference` has these fields:

| Field | Type | Contents |
| --- | --- | --- |
| `Book` | `string` | The book's name as stored in the translation |
| `Chapter` | `int` | The chapter number |
| `Verse` | `int` | The verse number |
| `Translation` | `string` | The abbreviation of the translation the verse came from |
| `VerseRef` | `*bible.Verse` | The verse itself. `VerseRef.Text` is its text |

The result is a `References` value, which has methods for the passage as a whole:

```go
refs, _ := b.ParseReference("John 3:16-17 KJV")

refs.Text()   // the text of the verses, joined with spaces
refs.Label()  // "John 3:16-17 KJV"
refs.String() // the text, then " - ", then the label
```

`Label` writes consecutive verses of a chapter as a range and starts each chapter with its number, so the verses of `Gen 1:31-2:3` are labelled `Genesis 1:31, 2:1-3 WEB`. `Reference.String()` does the same for a single verse, such as `Jesus wept. - John 11:35 KJV`.

**Translation tags.** A reference uses the default translation, which is the first one loaded, unless it ends with the abbreviation of a loaded translation. The tag is not case-sensitive, so `John 3:16 kjv` works. A tag that is not a loaded translation returns `ErrBibleNotFound`.

**Omitted verses.** Some translations leave out verses, such as Matthew 17:21. A range or a chapter returns the verses the translation has and skips the ones it leaves out. A range that holds no verses at all, or a single verse that is left out, returns `ErrVerseNotFound`.

**Errors.** `ParseReference` returns an error, and no references, in these cases. Test for them with `errors.Is`:

| Error | Message starts with | Cause |
| --- | --- | --- |
| `ErrNoBibles` | `no bibles loaded` | No translation is loaded |
| `ErrInvalidReference` | `invalid reference format` | The reference cannot be read, has no chapter, or has a range that runs backwards |
| `ErrBibleNotFound` | `bible not found` | The translation tag is not a loaded translation |
| `ErrBookNotFound` | `book not found` | The translation has no such book |
| `ErrChapterNotFound` | `chapter not found` | The book has no such chapter |
| `ErrVerseNotFound` | `verse not found` | A verse is past the end of its chapter, or none of the verses exist |

```go
_, err := b.ParseReference("John 3:16 ESV")
if errors.Is(err, gobible.ErrBibleNotFound) {
	// the ESV is not loaded
}
```

A range must stay inside its chapters. `Gen 1:30-40` returns `verse not found: Genesis 1:40` because Genesis 1 has 31 verses.

### Searching

`Search` returns every verse whose text contains a phrase, as `References` in the order of the translation's books. The match is not case-sensitive.

```go
// Search the default translation
refs, err := b.Search("jesus wept")
fmt.Println(refs.Label())
// John 11:35 KJV

// Search named translations, one after another
refs, err = b.Search("in the beginning", "KJV", "WEB")
```

A search that finds nothing returns no references and no error. An empty phrase returns an error, and a translation that is not loaded returns `ErrBibleNotFound`.

### Book Names

Book names are matched against a table of the 66 books of the Protestant canon. Each book has a name and a list of abbreviations. Matching ignores case, spaces, and periods, and the number of a book can be written as a digit, a Roman numeral, or an ordinal:

| Input | Book |
| --- | --- |
| `Genesis`, `genesis`, `Gen`, `Gen.`, `Ge` | Genesis |
| `1 Chronicles`, `1Chronicles`, `1 Chr`, `1Chr`, `1 Chron` | 1 Chronicles |
| `2 Kings`, `II Kings`, `2nd Kings`, `Second Kings`, `2 Ki` | 2 Kings |
| `Song of Solomon`, `Song of Songs`, `Song`, `Canticles` | Song of Solomon |
| `Psalms`, `Psalm`, `Ps` | Psalms |

```go
book, ok := bible.LookupBook("1 Chr") // the BooksTable entry for 1 Chronicles, true
book, ok = bible.BookByNumber(66)     // the BooksTable entry for Revelation, true

bible.NormalizeBookName("Ezk")        // "Ezekiel"
bible.NormalizeBookName("Not A Book") // "Not A Book" (returned unchanged)
bible.BookIsValid("1 Cor")            // true
bible.BookNumberFromName("Ezk")       // 26
bible.BookNumberFromName("Not A Book") // -1
```

`bible.BooksTable` holds the table. Each entry has the book's number (`BookNumber`), name (`Name`), abbreviations (`Alts`), testament (`Testament`: `OT` or `NT`), and genre (`Genre`).

`Jud` means Jude. Use `Judg` or `Jdg` for Judges.

### Editing and Saving

```go
kjv, _ := b.GetTranslation("KJV")

// Change a verse
kjv.GetBook("Genesis").GetChapter(1).GetVerse(1).SetText("New text")

// Set a verse, adding it when the chapter does not have it yet
kjv.GetBook("Genesis").GetChapter(1).SetVerse(32, "An added verse")

// Set a chapter's title
kjv.GetBook("Genesis").GetChapter(1).SetTitle("The Creation")

// Get a chapter, adding it when the book does not have it yet
chapter := kjv.GetBook("Genesis").GetChapterOrCreate(51)

// Add a book that is not in the canon
enoch := kjv.AddBook("Enoch")

// Write the translation to a file as indented Gobible JSON
err := kjv.Save("KJV-edited.json")

// Or get the indented JSON as a string
text, err := kjv.ToJSON()
```

`SetText`, `SetVerse`, `SetTitle`, and `GetChapterOrCreate` need a book or chapter that exists. Unlike the getters, they panic when called on the `nil` that a failed lookup returns.

`Bible.AddBook(name)` appends a book for material outside the canon. Its number is one above the highest in use and is never below 67, so it cannot take the number of a canonical book. Find it again with `GetBook` and the same name.

`AddBook` and `GetChapterOrCreate` return pointers that stop being valid when another book or chapter is added. Fetch the book or chapter again after adding more.

### Converting Between Formats

Load a translation in one format and write it out as Gobible JSON:

```go
b := gobible.NewGoBible()
if err := b.Load("WEB.xml"); err != nil {
	panic(err)
}

web, err := b.GetTranslation("WEB")
if err != nil {
	panic(err)
}
if err := web.Save("WEB.json"); err != nil {
	panic(err)
}
```

`Bible.Save` and `Bible.ToJSON` write indented JSON. `GoBible.GetBibleJSON("WEB")` returns the same data as a compact string.

### Custom Importers

An importer is any type with an `Import` method that reads a file and returns a `*bible.Bible`. Register it under a format name and `LoadFormat` can use it. Register a file extension as well and `Load` will choose it for files with that extension.

```go
type MyImporter struct{}

// Import reads a file
func (m *MyImporter) Import(filename string) (*bible.Bible, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return m.ImportReader(file)
}

// ImportReader is optional. It lets LoadReader use the format.
func (m *MyImporter) ImportReader(r io.Reader) (*bible.Bible, error) {
	b := &bible.Bible{
		Version: bible.Version{Name: "My Bible", Abbrev: "MYB"},
	}
	// read r and fill b.Books
	return b, nil
}

func init() {
	importer.RegisterImporter("myformat", func() importer.Importer {
		return &MyImporter{}
	})
	importer.RegisterExtension(".myb", "myformat")
}
```

```go
err := b.LoadFormat("bible.txt", "myformat")
err = b.Load("bible.myb")
```

| Function | Purpose |
| --- | --- |
| `importer.RegisterImporter(name, factory)` | Registers an importer under a format name. A name already in use is replaced |
| `importer.RegisterExtension(extension, name)` | Makes `Load` use a format for files with an extension |
| `importer.GetImporterNames()` | Lists the registered format names in alphabetical order |
| `importer.FormatForFile(filename)` | Returns the format registered for a file's extension |
| `importer.Import(name, filename)` | Runs an importer on a file without a `GoBible` |
| `importer.ImportReader(name, reader)` | Runs an importer on a reader without a `GoBible` |

Format names and extensions are not case-sensitive. `LoadReader` returns an error for a format whose importer has no `ImportReader` method.

## Gobible JSON Format

```json
{
  "version": {
    "name": "King James Version",
    "abbrev": "KJV",
    "publisher": "",
    "copyright": "",
    "language": "en"
  },
  "extra": {
    "preface": "",
    "foreword": "",
    "about": ""
  },
  "books": [
    {
      "number": 1,
      "name": "Genesis",
      "notes": "",
      "chapters": [
        {
          "number": 1,
          "name": "Genesis 1",
          "title": "The Creation",
          "verses": [
            {
              "number": 1,
              "text": "In the beginning God created the heaven and the earth.",
              "footnotes": [
                {
                  "marker": "a",
                  "text": "Or the heavens",
                  "start": 39,
                  "end": 39
                }
              ]
            }
          ]
        }
      ]
    }
  ]
}
```

| Field | Type | Notes |
| --- | --- | --- |
| `version.name` | string | The translation's full name |
| `version.abbrev` | string | Identifies the translation. Required |
| `version.publisher` | string | |
| `version.copyright` | string | |
| `version.language` | string | A language code such as `en` |
| `extra.preface`, `extra.foreword`, `extra.about` | string | Front matter, as Markdown |
| `books[].number` | number | 1 to 66 for the Protestant canon, in the usual order. 67 and above for other books |
| `books[].name` | string | The book's name as the translation prints it |
| `books[].notes` | string | Translation notes for the book |
| `chapters[].number` | number | |
| `chapters[].name` | string | Such as `Genesis 1` |
| `chapters[].title` | string | Left out when empty |
| `chapters[].content` | string | Content that is not a verse, as Markdown. Left out when empty |
| `chapters[].notes` | string | Notes that are not a verse, as Markdown. Left out when empty |
| `verses[].number` | number | |
| `verses[].text` | string | The verse as plain text |
| `verses[].footnotes[]` | array | Left out when empty. Each has `marker`, `text`, `start`, and `end` |
| `verses[].formatting[]` | array | Left out when empty. Each has `type`, `start`, and `end` |

Every field other than `version.abbrev` can be left out of a file you load. When the library writes JSON, every field without "left out when empty" is always written, as an empty string when it has no value.

**Footnotes.** `marker` is the footnote's label, such as `a`. Files written before version 1.3.0 stored it under the key `number`, which is still read. `start` and `end` give the place in the verse's text that the note belongs to, counted in characters from 0. They are equal when the note marks a point in the text. The OSIS importer fills in footnotes from `<note>` elements, with the marker taken from the note's `n` attribute.

**Formatting.** Each entry marks the text from `start` to `end` with a `type` of `bold`, `italic`, `underline`, `red-letter`, or `small-caps`. The library stores formatting and does not apply it, and neither importer fills it in.

Footnotes and formatting are being redesigned in [issue #6](https://github.com/solafide-dev/gobible/issues/6) and may change.

## Limitations

- Book names, book numbers, and the OSIS importer cover the 66 books of the Protestant canon. Support for other canons is tracked in [issue #5](https://github.com/solafide-dev/gobible/issues/5).
- A reference covers one book, and a whole book cannot be referenced by its name alone.
- Search matches an exact phrase. It has no word stemming, wildcards, or ranking.
- OSIS can be read and not written, and its inline markup is reduced to plain text.

## Development

```sh
git clone https://github.com/solafide-dev/gobible.git
cd gobible
go test ./...
```

The tests of the root package load `data/KJV.json` and `data/WEB.xml`. The same tests run on every push and pull request to `master`, on Go 1.21 and on the newest Go release.

Changes in each release are listed in [CHANGES.md](CHANGES.md). Bug reports and pull requests are welcome on [GitHub](https://github.com/solafide-dev/gobible/issues).

## License

Gobible is released under the [MIT License](LICENSE). The bundled King James Version and World English Bible texts are in the public domain.
