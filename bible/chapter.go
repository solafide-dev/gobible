package bible

// Chapter holds the number and verses of a chapter
type Chapter struct {
	Number  int     `json:"number"`
	Name    string  `json:"name"`
	Title   string  `json:"title,omitempty"`
	Content string  `json:"content,omitempty"` // optional content that is not a verse, in markdown format
	Notes   string  `json:"notes,omitempty"`   // optional notes that are not a verse, in markdown format
	Verses  []Verse `json:"verses"`
}

// GetVerseCount returns the number of verses stored in the chapter. A
// translation that leaves out a verse has a count below its last verse number.
func (c *Chapter) GetVerseCount() int {
	if c == nil {
		return 0
	}
	return len(c.Verses)
}

// GetLastVerseNumber returns the highest verse number stored in the chapter,
// or 0 when it has no verses.
func (c *Chapter) GetLastVerseNumber() int {
	if c == nil {
		return 0
	}
	last := 0
	for i := range c.Verses {
		if c.Verses[i].Number > last {
			last = c.Verses[i].Number
		}
	}
	return last
}

// GetVerse returns the verse stored in this chapter, or nil when it is missing.
// It is safe to call on a nil Chapter.
func (c *Chapter) GetVerse(number int) *Verse {
	if c == nil {
		return nil
	}
	for i := range c.Verses {
		if c.Verses[i].Number == number {
			return &c.Verses[i]
		}
	}
	return nil
}

// GetVerses returns copies of the verses numbered from start to end, inclusive.
func (c *Chapter) GetVerses(start, end int) []Verse {
	if c == nil {
		return nil
	}
	var verses []Verse
	for k := range c.Verses {
		verse := &c.Verses[k]
		if verse.Number >= start && verse.Number <= end {
			verses = append(verses, *verse)
		}
	}
	return verses
}

// Set chapter title
func (c *Chapter) SetTitle(title string) {
	c.Title = title
}

// Set verse text, optionally adding the verse if its missing
func (c *Chapter) SetVerse(number int, text string) {
	for k := range c.Verses {
		verse := &c.Verses[k]
		if verse.Number == number {
			verse.Text = text
			return
		}
	}
	c.Verses = append(c.Verses, Verse{
		Number: number,
		Text:   text,
	})
}
