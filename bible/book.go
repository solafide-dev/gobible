package bible

// Book holds the name and chapters of a book
type Book struct {
	Number   int       `json:"number"`
	Name     string    `json:"name"`
	Notes    string    `json:"notes"` // translation notes that might be relevant to store
	Chapters []Chapter `json:"chapters"`
}

// GetName returns the book's name as stored in the translation.
func (b *Book) GetName() string {
	if b == nil {
		return ""
	}
	return b.Name
}

// GetEnglishName uses the book number to get the English name of the book.
// It returns "" for a book that is not in the Protestant canon.
func (b *Book) GetEnglishName() string {
	return b.data().Name
}

// Testament returns "OT" or "NT", or "" for a book that is not in the
// Protestant canon.
func (b *Book) Testament() string {
	return b.data().Testament
}

// Genre returns the book's genre (Law, History, Wisdom, Prophets, Gospels,
// Epistles, or Apocalyptic), or "" for a book that is not in the Protestant
// canon.
func (b *Book) Genre() string {
	return b.data().Genre
}

func (b *Book) data() BookData {
	if b == nil {
		return BookData{}
	}
	data, _ := BookByNumber(b.Number)
	return data
}

// GetChapterOrCreate returns the chapter with the given number, adding it to
// the book when it is missing. The pointer stops being valid when another
// chapter is added.
func (b *Book) GetChapterOrCreate(number int) *Chapter {
	chapter := b.GetChapter(number)
	if chapter == nil {
		// Not found? Add it.
		b.Chapters = append(b.Chapters, Chapter{
			Number: number,
		})
		return &b.Chapters[len(b.Chapters)-1]
	}
	return chapter
}

// GetChapter returns the chapter with the given number, or nil when the book
// has no such chapter. It is safe to call on a nil Book.
func (b *Book) GetChapter(number int) *Chapter {
	if b == nil {
		return nil
	}
	for k := range b.Chapters {
		chapter := &b.Chapters[k]
		if chapter.Number == number {
			return chapter
		}
	}
	return nil
}

// GetChapterCount returns the number of chapters stored in the book.
func (b *Book) GetChapterCount() int {
	if b == nil {
		return 0
	}
	return len(b.Chapters)
}
