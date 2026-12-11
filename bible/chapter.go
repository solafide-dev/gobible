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

func (c *Chapter) GetVerseCount() int {
	return len(c.Verses)
}

// GetVerse returns the verse stored in this chapter, or nil when it is missing.
func (c *Chapter) GetVerse(number int) *Verse {
	for i := range c.Verses {
		if c.Verses[i].Number == number {
			return &c.Verses[i]
		}
	}
	return nil
}

func (c *Chapter) GetVerses(start, end int) []Verse {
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
