# 1.3.0

Behavior changes:
- `ParseReference` returns `ErrBibleNotFound` for a translation tag that is not loaded. It used to ignore the tag and use the default translation
- `ParseReference` error messages for references that cannot be read now start with `invalid reference format`. The `invalid chapter format` and `strconv.Atoi` messages are gone
- A translation must have an abbreviation. `Load`, `LoadFormat`, and `LoadObject` return `ErrNoAbbreviation` without one, as `LoadString` already did
- Translation abbreviations and format names are not case-sensitive. `KJV` and `kjv` are the same translation, and loading both returns `ErrAlreadyLoaded`
- `Load` chooses the format by file extension, so a `.xml` or `.osis` file is read as OSIS. Files with other extensions are still read as Gobible JSON
- The OSIS importer replaces each run of white space in a verse with one space. This changes 5,222 verses of the bundled World English Bible that held runs of spaces
- `Bible.AddBook` numbers a new book from 67 up, so it cannot take the number of a canonical book
- `BookNumberFromName` accepts abbreviations as well as full names
- The genre of Acts is `History`. It was `Acts`
- A footnote's marker is written under the JSON key `marker`. It was `number`, which is still read
- The module requires Go 1.21 or later. It was Go 1.27. Tests run on Go 1.21 and the newest Go release

Fixes:
- The OSIS importer keeps the words inside inline elements such as `<q>`, `<transChange>`, and `<divineName>`
- The OSIS importer finds books nested inside other elements, such as `<div type="bookGroup">`
- The OSIS importer reads milestone verses and chapters (`sID` and `eID`)
- The OSIS importer returns an error for a verse whose `osisID` has no chapter and verse number, where it used to store verse 0
- `ParseReference` handles translations that leave out verses: a range skips them, and the end of a chapter is its highest verse number
- Numbered books are found with or without a space (`1 Chr` and `1Chr`, `1 Samuel` and `1Samuel`)
- `GetChapter`, `GetVerse`, and the other getters return a zero value on a nil receiver, so `GetBook(x).GetChapter(y).GetVerse(z)` no longer panics when a step is missing
- The zero value of `GoBible` can be loaded into without a panic
- `LoadObject` no longer reorders the caller's list of books, and `GetTranslations` returns a copy

Additions:
- References for a chapter (`John 3`), a range of chapters (`Gen 1-2`), lists (`John 3:16,18; 4:1`), and verses of one-chapter books (`Jude 5`). En dashes, em dashes, and spaces around separators are accepted
- A translation whose abbreviation starts with a digit can be used as a translation tag
- Error values for `errors.Is`: `ErrNoBibles`, `ErrBibleNotFound`, `ErrAlreadyLoaded`, `ErrNoAbbreviation`, `ErrInvalidReference`, `ErrBookNotFound`, `ErrChapterNotFound`, `ErrVerseNotFound`
- `References.Text()`, `References.Label()`, and `References.String()`
- `GoBible.Search()` finds the verses that contain a phrase
- `GoBible.LoadReader()` loads a translation from an `io.Reader`
- `importer.ReaderImporter`, `importer.ImportReader()`, `importer.RegisterExtension()`, and `importer.FormatForFile()`
- `Book.Testament()`, `Book.Genre()`, `Book.GetChapterCount()`, and `Chapter.GetLastVerseNumber()`
- `bible.LookupBook()` and `bible.BookByNumber()`
- Book names ignore periods and accept Roman numerals and ordinals (`II Kings`, `2nd Kings`, `Second Kings`). New abbreviations: `1 Chron`, `2 Chron`, `Eccles`, `Canticles`, `Jud` (Jude), `Revelations`
- The OSIS importer stores each `<note>` in a verse as a footnote
- `GoBible` is safe for use by several goroutines
- Tests for the `bible` and `importer` packages

# 1.2.0
- OSIS import keeps 1 Samuel, 2 Samuel, 1 Kings, 2 Kings, Ecclesiastes, and Philemon, and copies publisher, copyright, and language
- `ParseReference` returns errors for unknown books, missing chapters, missing verses, and reversed ranges
- `Psalm` is accepted as a name for Psalms
- `GetVerse` returns the stored verse, so edits persist
- `Unload` removes the translation from the loaded list
- Books are ordered by book number after load
- Removed the workflow that published the README to solafide-dev.github.io
- Tests run on Go 1.27

# 1.1.1
- Added additional meta data to bible objects
# 1.1.0
- Added ability to load bibles from bible.Bible objects with `GoBible.LoadObject()` method
- Added `bible.Bible.ToJSON()` method to convert a bible.Bible object to JSON

# 1.0.0
- Initial Release
