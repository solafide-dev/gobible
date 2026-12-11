package gobible

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	bible "github.com/solafide-dev/gobible/bible"
)

type References []Reference

type Reference struct {
	Book        string
	Chapter     int
	Verse       int
	Translation string
	VerseRef    *bible.Verse
}

func (r *Reference) String() string {
	text := ""
	if r.VerseRef != nil {
		text = r.VerseRef.Text
	}
	return text + " - " + r.Book + " " + strconv.Itoa(r.Chapter) + ":" + strconv.Itoa(r.Verse) + " " + r.Translation
}

// Take a string and return a References object
// Example Inputs:
//
//	John 3:16
//	John 3:16-18
//	1 Cor 1:2-5
//	1 Cor 1:2-2:5
//	Psalm 23:1
//
// Also supports translations tagged at the end:
//
//	John 3:16 ESV
//	John 3:16 KJV
func (g *GoBible) ParseReference(reference string) (References, error) {
	if len(g.bibles) == 0 || len(g.loaded) == 0 {
		return nil, errors.New("no bibles loaded")
	}

	parts := strings.Fields(strings.TrimSpace(reference))
	if len(parts) < 2 {
		return nil, errors.New("invalid reference format")
	}

	// By default, use the first translation that is still loaded.
	translation := g.loaded[0]
	b := g.bibles[translation]
	if b == nil {
		return nil, errors.New("bible not found")
	}

	// A trailing token that does not start with a digit is a translation tag.
	// Unknown tags are ignored and the default translation is used.
	potentialTranslation := parts[len(parts)-1]
	if _, err := strconv.Atoi(string(potentialTranslation[0])); err != nil {
		parts = parts[:len(parts)-1]
		for name := range g.bibles {
			if strings.EqualFold(name, potentialTranslation) {
				translation = name
				b = g.bibles[translation]
				break
			}
		}
	}

	if len(parts) < 2 {
		return nil, errors.New("invalid reference format")
	}
	if b == nil {
		return nil, errors.New("bible not found")
	}

	book := strings.Join(parts[:len(parts)-1], " ")
	chapterVerseParts := strings.Split(parts[len(parts)-1], "-")

	chapterParts := strings.Split(chapterVerseParts[0], ":")
	if len(chapterParts) != 2 {
		return nil, errors.New("invalid chapter format")
	}

	startChapter, err := strconv.Atoi(chapterParts[0])
	if err != nil {
		return nil, err
	}
	startVerse, err := strconv.Atoi(chapterParts[1])
	if err != nil {
		return nil, err
	}

	endChapter := startChapter
	endVerse := startVerse
	if len(chapterVerseParts) > 1 {
		endParts := strings.Split(chapterVerseParts[1], ":")
		if len(endParts) == 2 {
			endChapter, err = strconv.Atoi(endParts[0])
			if err != nil {
				return nil, err
			}
			endVerse, err = strconv.Atoi(endParts[1])
			if err != nil {
				return nil, err
			}
		} else if len(endParts) == 1 {
			endVerse, err = strconv.Atoi(endParts[0])
			if err != nil {
				return nil, err
			}
		} else {
			return nil, errors.New("invalid reference format")
		}
	}

	if startChapter > endChapter {
		return nil, errors.New("invalid reference format: start chapter greater than end chapter")
	}
	if startChapter == endChapter && startVerse > endVerse {
		return nil, errors.New("invalid reference format: start verse greater than end verse")
	}

	bk := b.GetBook(book)
	if bk == nil {
		return nil, errors.New("book not found: " + book)
	}

	var references []Reference
	for chapter := startChapter; chapter <= endChapter; chapter++ {
		ch := bk.GetChapter(chapter)
		if ch == nil {
			return nil, fmt.Errorf("chapter not found: %s %d", bk.Name, chapter)
		}

		start, end := startVerse, endVerse
		if chapter > startChapter {
			start = 1
		}
		if chapter < endChapter {
			end = ch.GetVerseCount()
		}
		if start > end {
			return nil, errors.New("invalid reference format: start verse greater than end verse")
		}

		for verse := start; verse <= end; verse++ {
			v := ch.GetVerse(verse)
			if v == nil {
				return nil, fmt.Errorf("verse not found: %s %d:%d", bk.Name, chapter, verse)
			}
			references = append(references, Reference{
				Book:        bk.Name,
				Chapter:     chapter,
				Verse:       verse,
				Translation: translation,
				VerseRef:    v,
			})
		}
	}

	return references, nil
}
