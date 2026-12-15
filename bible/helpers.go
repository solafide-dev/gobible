package bible

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// ordinals maps the ways a book's number can be written to its digit.
var ordinals = map[string]string{
	"i": "1", "ii": "2", "iii": "3",
	"1st": "1", "2nd": "2", "3rd": "3",
	"first": "1", "second": "2", "third": "3",
}

// LookupBook finds a book of the Protestant canon by its name or one of its
// abbreviations. Matching ignores case, spaces, and periods, so "1 Chr",
// "1Chr", and "1 chr." all find 1 Chronicles. The number of a book can also be
// written as a Roman numeral or an ordinal ("II Kings", "2nd Kings",
// "Second Kings").
func LookupBook(name string) (BookData, bool) {
	if book, ok := lookupBook(name); ok {
		return book, true
	}
	fields := strings.Fields(name)
	if len(fields) >= 2 {
		if digit, ok := ordinals[strings.ToLower(strings.TrimSuffix(fields[0], "."))]; ok {
			return lookupBook(digit + " " + strings.Join(fields[1:], " "))
		}
	}
	return BookData{}, false
}

func lookupBook(name string) (BookData, bool) {
	if !hasNameRune(name) {
		return BookData{}, false
	}
	for _, book := range BooksTable {
		if looseEqual(name, book.Name) {
			return book, true
		}
		for _, alt := range book.Alts {
			if looseEqual(name, alt) {
				return book, true
			}
		}
	}
	return BookData{}, false
}

// BookByNumber returns the book of the Protestant canon with the given number
// (1 for Genesis through 66 for Revelation).
func BookByNumber(number int) (BookData, bool) {
	for _, book := range BooksTable {
		if book.BookNumber == number {
			return book, true
		}
	}
	return BookData{}, false
}

// NormalizeBookName returns the full English name for a book name or
// abbreviation (e.g. "Ezk" -> "Ezekiel"). A name that is not recognized is
// returned unchanged.
func NormalizeBookName(bookIn string) string {
	if book, ok := LookupBook(bookIn); ok {
		return book.Name
	}
	return bookIn
}

// BookIsValid reports whether a name or abbreviation is a book of the
// Protestant canon.
func BookIsValid(bookIn string) bool {
	_, ok := LookupBook(bookIn)
	return ok
}

// BookNumberFromName returns the book number for a book name or abbreviation,
// or -1 when the name is not recognized.
func BookNumberFromName(name string) int {
	if book, ok := LookupBook(name); ok {
		return book.BookNumber
	}
	return -1
}

// skipped reports whether a rune is ignored when book names are compared.
func skipped(r rune) bool {
	return r == '.' || unicode.IsSpace(r)
}

func hasNameRune(s string) bool {
	for _, r := range s {
		if !skipped(r) {
			return true
		}
	}
	return false
}

// nextNameRune returns the next rune of s at or after i that is not skipped,
// and the index that follows it. It returns -1 at the end of the string.
func nextNameRune(s string, i int) (rune, int) {
	for i < len(s) {
		r, size := utf8.DecodeRuneInString(s[i:])
		i += size
		if !skipped(r) {
			return unicode.ToLower(r), i
		}
	}
	return -1, i
}

// looseEqual compares two book names, ignoring case, spaces, and periods.
func looseEqual(a, b string) bool {
	i, j := 0, 0
	for {
		var ra, rb rune
		ra, i = nextNameRune(a, i)
		rb, j = nextNameRune(b, j)
		if ra != rb {
			return false
		}
		if ra == -1 {
			return true
		}
	}
}
