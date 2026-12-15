package bible

import (
	"encoding/json"
	"strings"
)

// Verse holds the number and text of a verse
type Verse struct {
	Number     int          `json:"number"`
	Text       string       `json:"text"`
	Footnotes  []Footnote   `json:"footnotes,omitempty"`  // optional
	Formatting []Formatting `json:"formatting,omitempty"` // optional
}

// SetText replaces the verse's text.
func (v *Verse) SetText(text string) {
	v.Text = text
}

// Footnote is a note attached to a verse. Start and End give the place in the
// verse's text that the note belongs to, counted in characters from 0. They are
// equal when the note marks a point instead of a span of text.
//
// Marker is stored under the JSON key "marker". Files written before version
// 1.3.0 stored it under "number", which is still read.
type Footnote struct {
	Marker string `json:"marker"`
	Text   string `json:"text"`
	Start  int    `json:"start"`
	End    int    `json:"end"`
}

// UnmarshalJSON reads a footnote, taking the marker from the older "number"
// key when there is no "marker" key.
func (f *Footnote) UnmarshalJSON(data []byte) error {
	type plain Footnote
	aux := struct {
		*plain
		Legacy json.RawMessage `json:"number"`
	}{plain: (*plain)(f)}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	if f.Marker == "" && len(aux.Legacy) > 0 && string(aux.Legacy) != "null" {
		var text string
		if err := json.Unmarshal(aux.Legacy, &text); err != nil {
			// A marker written as a bare number
			text = strings.TrimSpace(string(aux.Legacy))
		}
		f.Marker = text
	}
	return nil
}

type FormattingType string

// define valid FormattingType values
const (
	FormatBold      FormattingType = "bold"
	FormatItalic    FormattingType = "italic"
	FormatUnderline FormattingType = "underline"
	FormatRedLetter FormattingType = "red-letter"
	FormatSmallCaps FormattingType = "small-caps"
)

// Formatting marks a span of a verse's text, from Start to End, as having a
// format. The library stores formatting and does not apply it.
type Formatting struct {
	Type  FormattingType `json:"type"`
	Start int            `json:"start"`
	End   int            `json:"end"`
}
