package gobible

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	bible "github.com/solafide-dev/gobible/bible"
)

// Errors returned by ParseReference. Test for them with errors.Is.
var (
	// ErrInvalidReference is returned when a reference cannot be understood.
	ErrInvalidReference = errors.New("invalid reference format")
	// ErrBookNotFound is returned when the translation has no such book.
	ErrBookNotFound = errors.New("book not found")
	// ErrChapterNotFound is returned when the book has no such chapter.
	ErrChapterNotFound = errors.New("chapter not found")
	// ErrVerseNotFound is returned when the chapter has no such verse.
	ErrVerseNotFound = errors.New("verse not found")
)

// References is a list of verses, usually the result of ParseReference.
type References []Reference

// Reference is one verse of one translation.
type Reference struct {
	Book        string
	Chapter     int
	Verse       int
	Translation string
	VerseRef    *bible.Verse
}

// String returns the verse's text followed by its reference, such as
// "Jesus wept. - John 11:35 KJV".
func (r *Reference) String() string {
	text := ""
	if r.VerseRef != nil {
		text = r.VerseRef.Text
	}
	return text + " - " + r.Book + " " + strconv.Itoa(r.Chapter) + ":" + strconv.Itoa(r.Verse) + " " + r.Translation
}

// Text returns the text of the verses joined with spaces.
func (r References) Text() string {
	texts := make([]string, 0, len(r))
	for i := range r {
		if r[i].VerseRef != nil && r[i].VerseRef.Text != "" {
			texts = append(texts, r[i].VerseRef.Text)
		}
	}
	return strings.Join(texts, " ")
}

// Label returns a compact description of the verses, such as
// "Genesis 1:31, 2:1-3 WEB". Consecutive verses of a chapter are written as a
// range. Verses from different books or translations are separated by "; ".
func (r References) Label() string {
	var out strings.Builder
	for i := 0; i < len(r); {
		// One group is a run of verses from the same book and translation.
		if i > 0 {
			out.WriteString("; ")
		}
		book, translation := r[i].Book, r[i].Translation
		out.WriteString(book)
		out.WriteByte(' ')

		chapter := 0
		first := true
		for i < len(r) && r[i].Book == book && r[i].Translation == translation {
			// One run is a set of consecutive verses in one chapter.
			start := i
			for i+1 < len(r) && r[i+1].Book == book && r[i+1].Translation == translation &&
				r[i+1].Chapter == r[i].Chapter && r[i+1].Verse == r[i].Verse+1 {
				i++
			}
			if !first {
				out.WriteString(", ")
			}
			first = false
			if r[start].Chapter != chapter {
				chapter = r[start].Chapter
				out.WriteString(strconv.Itoa(chapter))
				out.WriteByte(':')
			}
			out.WriteString(strconv.Itoa(r[start].Verse))
			if i > start {
				out.WriteByte('-')
				out.WriteString(strconv.Itoa(r[i].Verse))
			}
			i++
		}

		if translation != "" {
			out.WriteByte(' ')
			out.WriteString(translation)
		}
	}
	return out.String()
}

// String returns the text of the verses followed by their label, such as
// "Jesus wept. - John 11:35 KJV".
func (r References) String() string {
	if len(r) == 0 {
		return ""
	}
	return r.Text() + " - " + r.Label()
}

// ParseReference takes a reference and returns one Reference for each verse.
//
// Example inputs:
//
//	John 3:16           a verse
//	John 3:16-18        a range of verses
//	1 Cor 1:2-2:5       a range of verses across chapters
//	John 3              a chapter
//	Gen 1-2             a range of chapters
//	Gen 1-2:3           the start of a chapter to a verse
//	John 3:16,18        a list of verses
//	John 3:16-18,20; 4:1  a list of ranges
//	Jude 5              a verse of a book with one chapter
//
// A hyphen, an en dash, or an em dash marks a range. A number after a comma is
// a verse when it follows a verse, and a chapter when it follows a chapter. A
// number after a semicolon is a chapter.
//
// A translation can be tagged at the end. The tag is not case-sensitive:
//
//	John 3:16 KJV
//	John 3:16-18 web
//
// Without a tag, the first translation loaded is used. A tag that is not a
// loaded translation returns ErrBibleNotFound.
//
// A range may cover verse numbers that the translation leaves out, as long as
// it holds at least one verse and does not run past the end of a chapter.
func (g *GoBible) ParseReference(reference string) (References, error) {
	g.mu.RLock()
	defer g.mu.RUnlock()

	if len(g.bibles) == 0 || len(g.loaded) == 0 {
		return nil, ErrNoBibles
	}

	parts := strings.Fields(dashes.Replace(reference))
	if len(parts) < 2 {
		return nil, ErrInvalidReference
	}

	// By default, use the first translation that is still loaded.
	translation := g.loaded[0]

	// A trailing token that names a loaded translation is a translation tag.
	// Anything else that follows the passage is an unknown translation.
	last := parts[len(parts)-1]
	if name, ok := g.resolve(last); ok && len(parts) >= 3 {
		translation = name
		parts = parts[:len(parts)-1]
	} else if !isPassage(last) && isPassage(parts[len(parts)-2]) {
		return nil, fmt.Errorf("%w: %s", ErrBibleNotFound, last)
	}

	b := g.bibles[translation]
	if b == nil {
		return nil, ErrBibleNotFound
	}

	// The passage starts at the first token after the book's name that is made
	// of numbers. The first token is never the passage: it may be the number of
	// a book such as 1 Corinthians.
	start := 0
	for i := 1; i < len(parts); i++ {
		if isPassage(parts[i]) {
			start = i
			break
		}
	}
	if start == 0 {
		return nil, ErrInvalidReference
	}
	for _, part := range parts[start:] {
		// A separator may stand alone, as in "John 3:16 - 18".
		if !isPassage(part) && strings.Trim(part, ":-,;") != "" {
			return nil, ErrInvalidReference
		}
	}

	name := strings.Join(parts[:start], " ")
	passage := strings.Join(parts[start:], "")

	bk := b.GetBook(name)
	if bk == nil {
		return nil, fmt.Errorf("%w: %s", ErrBookNotFound, name)
	}

	ranges, err := parsePassage(passage, bk)
	if err != nil {
		return nil, err
	}

	var references References
	for _, r := range ranges {
		references, err = r.collect(references, bk, translation)
		if err != nil {
			return nil, err
		}
	}
	if len(references) == 0 {
		return nil, fmt.Errorf("%w: %s %s", ErrVerseNotFound, bk.Name, passage)
	}

	return references, nil
}

// dashes turns the dashes people type for a range into a hyphen.
var dashes = strings.NewReplacer("–", "-", "—", "-", "‒", "-", "‐", "-", "‑", "-", "−", "-")

// isPassage reports whether a token is part of the chapters and verses of a
// reference: it holds a digit, and only digits and separators.
func isPassage(token string) bool {
	digit := false
	for _, r := range token {
		switch {
		case r >= '0' && r <= '9':
			digit = true
		case r == ':' || r == '-' || r == ',' || r == ';':
		default:
			return false
		}
	}
	return digit
}

// verseRange is a range of verses in one book. A start verse of 0 means the
// start of the start chapter, and an end verse of 0 means the end of the end
// chapter.
type verseRange struct {
	startChapter, startVerse int
	endChapter, endVerse     int
}

// point is a chapter and verse as written. It has no verse when the verse was
// not written, and no chapter when a lone number is a verse.
type point struct {
	chapter, verse       int
	hasChapter, hasVerse bool
}

// parsePoint parses "3" or "3:16".
func parsePoint(text string) (point, error) {
	numbers := strings.Split(text, ":")
	if len(numbers) > 2 {
		return point{}, fmt.Errorf("%w: %s", ErrInvalidReference, text)
	}
	values := make([]int, len(numbers))
	for i, number := range numbers {
		value, err := strconv.Atoi(number)
		if err != nil || value < 0 {
			return point{}, fmt.Errorf("%w: %s", ErrInvalidReference, text)
		}
		values[i] = value
	}
	if len(values) == 2 {
		return point{chapter: values[0], verse: values[1], hasChapter: true, hasVerse: true}, nil
	}
	return point{chapter: values[0], hasChapter: true}, nil
}

// parsePassage parses the chapters and verses of a reference, such as
// "3:16-18,20;4:1", into ranges.
func parsePassage(passage string, bk *bible.Book) ([]verseRange, error) {
	// In a book with one chapter, a lone number is a verse ("Jude 5"), unless
	// the whole passage is that chapter's number ("Jude 1").
	onlyChapter := 0
	if len(bk.Chapters) == 1 {
		onlyChapter = bk.Chapters[0].Number
		if passage == strconv.Itoa(onlyChapter) {
			return []verseRange{{startChapter: onlyChapter, endChapter: onlyChapter}}, nil
		}
	}

	var ranges []verseRange
	chapter := 0         // the chapter a lone verse number belongs to
	verses := false      // the last segment ended at a verse
	separator := byte(0) // the separator before the segment being read

	for len(passage) > 0 {
		segment := passage
		next := strings.IndexAny(passage, ",;")
		var following byte
		if next >= 0 {
			segment = passage[:next]
			following = passage[next]
			passage = passage[next+1:]
			if passage == "" {
				return nil, ErrInvalidReference
			}
		} else {
			passage = ""
		}

		ends := strings.Split(segment, "-")
		if len(ends) > 2 {
			return nil, fmt.Errorf("%w: %s", ErrInvalidReference, segment)
		}

		start, err := parsePoint(ends[0])
		if err != nil {
			return nil, err
		}
		if !start.hasVerse {
			switch {
			case onlyChapter != 0:
				start = point{chapter: onlyChapter, verse: start.chapter, hasChapter: true, hasVerse: true}
			case separator == ',' && verses:
				start = point{chapter: chapter, verse: start.chapter, hasChapter: true, hasVerse: true}
			}
		}

		end := start
		if len(ends) == 2 {
			end, err = parsePoint(ends[1])
			if err != nil {
				return nil, err
			}
			// A lone number ends a range of verses in the same chapter, or a
			// range of chapters.
			if !end.hasVerse && start.hasVerse {
				end = point{chapter: start.chapter, verse: end.chapter, hasChapter: true, hasVerse: true}
			}
		}

		if start.chapter > end.chapter {
			return nil, fmt.Errorf("%w: start chapter greater than end chapter", ErrInvalidReference)
		}
		if start.chapter == end.chapter && start.hasVerse && end.hasVerse && start.verse > end.verse {
			return nil, fmt.Errorf("%w: start verse greater than end verse", ErrInvalidReference)
		}
		if (start.hasVerse && start.verse == 0) || (end.hasVerse && end.verse == 0) {
			return nil, fmt.Errorf("%w: %s %d:0", ErrVerseNotFound, bk.Name, start.chapter)
		}

		ranges = append(ranges, verseRange{
			startChapter: start.chapter,
			startVerse:   start.verse,
			endChapter:   end.chapter,
			endVerse:     end.verse,
		})

		chapter = end.chapter
		verses = end.hasVerse
		separator = following
	}

	if len(ranges) == 0 {
		return nil, ErrInvalidReference
	}
	return ranges, nil
}

// collect appends the verses of a range to a list of references.
func (r verseRange) collect(references References, bk *bible.Book, translation string) (References, error) {
	for number := r.startChapter; number <= r.endChapter; number++ {
		chapter := bk.GetChapter(number)
		if chapter == nil {
			return nil, fmt.Errorf("%w: %s %d", ErrChapterNotFound, bk.Name, number)
		}

		// The verses wanted from this chapter. A verse written in the reference
		// must not be past the end of its chapter.
		last := chapter.GetLastVerseNumber()
		low, high := 1, last
		if number == r.startChapter && r.startVerse != 0 {
			low = r.startVerse
			if low > last {
				return nil, fmt.Errorf("%w: %s %d:%d", ErrVerseNotFound, bk.Name, number, low)
			}
		}
		if number == r.endChapter && r.endVerse != 0 {
			high = r.endVerse
			if high > last {
				return nil, fmt.Errorf("%w: %s %d:%d", ErrVerseNotFound, bk.Name, number, high)
			}
		}

		found := false
		for i := range chapter.Verses {
			verse := &chapter.Verses[i]
			if verse.Number < low || verse.Number > high {
				continue
			}
			found = true
			references = append(references, Reference{
				Book:        bk.Name,
				Chapter:     number,
				Verse:       verse.Number,
				Translation: translation,
				VerseRef:    verse,
			})
		}
		// A translation may leave out verses inside a range, but not all of them.
		if !found && (r.startVerse != 0 || r.endVerse != 0) && low <= high {
			return nil, fmt.Errorf("%w: %s %d:%d", ErrVerseNotFound, bk.Name, number, low)
		}
	}
	return references, nil
}
