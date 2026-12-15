package gobible

import (
	"errors"
	"strings"
)

// Search returns every verse whose text contains the query, in the order of
// the translation's books. The match is not case-sensitive. With no
// translation named, the first translation loaded is searched. With several,
// each is searched in turn.
func (g *GoBible) Search(query string, translations ...string) (References, error) {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return nil, errors.New("search query is empty")
	}

	g.mu.RLock()
	defer g.mu.RUnlock()

	if len(g.loaded) == 0 {
		return nil, ErrNoBibles
	}
	if len(translations) == 0 {
		translations = g.loaded[:1]
	}

	var references References
	for _, translation := range translations {
		name, ok := g.resolve(translation)
		if !ok {
			return nil, ErrBibleNotFound
		}
		b := g.bibles[name]
		for i := range b.Books {
			book := &b.Books[i]
			for j := range book.Chapters {
				chapter := &book.Chapters[j]
				for k := range chapter.Verses {
					verse := &chapter.Verses[k]
					if strings.Contains(strings.ToLower(verse.Text), query) {
						references = append(references, Reference{
							Book:        book.Name,
							Chapter:     chapter.Number,
							Verse:       verse.Number,
							Translation: name,
							VerseRef:    verse,
						})
					}
				}
			}
		}
	}
	return references, nil
}
