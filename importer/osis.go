package importer

import (
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode/utf8"

	bible "github.com/solafide-dev/gobible/bible"
)

// Osis imports OSIS XML. Its fields describe the layout of a plain OSIS
// document, with every verse written as a container element.
type Osis struct {
	XMLName        xml.Name `xml:"osis"`
	Text           string   `xml:",chardata"`
	Xmlns          string   `xml:"xmlns,attr"`
	SchemaLocation string   `xml:"schemaLocation,attr"`
	Xsi            string   `xml:"xsi,attr"`
	OsisText       struct {
		Text        string `xml:",chardata"`
		OsisRefWork string `xml:"osisRefWork,attr"`
		OsisIDWork  string `xml:"osisIDWork,attr"`
		Lang        string `xml:"lang,attr"`
		Header      struct {
			Text         string `xml:",chardata"`
			RevisionDesc struct {
				Text string `xml:",chardata"`
				Date string `xml:"date"`
				P    string `xml:"p"`
			} `xml:"revisionDesc"`
			Work struct {
				Text        string `xml:",chardata"`
				OsisWork    string `xml:"osisWork,attr"`
				Title       string `xml:"title"`
				Contributor string `xml:"contributor"`
				Creator     []struct {
					Text string `xml:",chardata"`
					Role string `xml:"role,attr"`
				} `xml:"creator"`
				Subject     string `xml:"subject"`
				Date        string `xml:"date"`
				Description string `xml:"description"`
				Publisher   string `xml:"publisher"`
				Type        struct {
					Text string `xml:",chardata"`
					Type string `xml:"type,attr"`
				} `xml:"type"`
				Identifier struct {
					Text string `xml:",chardata"`
					Type string `xml:"type,attr"`
				} `xml:"identifier"`
				Source   string `xml:"source"`
				Language struct {
					Text string `xml:",chardata"`
					Type string `xml:"type,attr"`
				} `xml:"language"`
				Relation  string `xml:"relation"`
				Coverage  string `xml:"coverage"`
				Rights    string `xml:"rights"`
				Scope     string `xml:"scope"`
				RefSystem string `xml:"refSystem"`
			} `xml:"work"`
		} `xml:"header"`
		Div []struct {
			Text    string `xml:",chardata"`
			OsisID  string `xml:"osisID,attr"`
			Type    string `xml:"type,attr"`
			Chapter []struct {
				Text   string `xml:",chardata"`
				OsisID string `xml:"osisID,attr"`
				Verse  []struct {
					Text   string `xml:",chardata"`
					OsisID string `xml:"osisID,attr"`
				} `xml:"verse"`
			} `xml:"chapter"`
		} `xml:"div"`
	} `xml:"osisText"`
}

// osisWork is the part of an OSIS <work> header that is kept.
type osisWork struct {
	OsisWork  string `xml:"osisWork,attr"`
	Title     string `xml:"title"`
	Publisher string `xml:"publisher"`
	Rights    string `xml:"rights"`
	Language  string `xml:"language"`
}

// osisSkipped lists the elements whose text is not part of a verse's text.
var osisSkipped = map[string]bool{
	"note":  true,
	"title": true,
}

// osisBreaks lists the elements that separate words even with no space around them.
var osisBreaks = map[string]bool{
	"l": true, "lb": true, "lg": true, "p": true, "div": true,
	"milestone": true, "list": true, "item": true,
}

// Import reads an OSIS XML file.
func (o *Osis) Import(filename string) (*bible.Bible, error) {
	return importFile(filename, o.ImportReader)
}

// ImportReader reads OSIS XML from a reader.
//
// Verses are read in both forms OSIS allows: as containers
// (<verse osisID="Gen.1.1">text</verse>) and as milestones
// (<verse sID="Gen.1.1" osisID="Gen.1.1"/>text<verse eID="Gen.1.1"/>).
// Each verse is placed by its osisID, so books may sit at any depth. The text
// of inline elements is kept. Notes are stored as footnotes, and titles are
// left out. Books outside the Protestant canon are skipped.
func (o *Osis) ImportReader(r io.Reader) (*bible.Bible, error) {
	p := &osisParser{b: &bible.Bible{}, books: map[int]*bible.Book{}}
	d := xml.NewDecoder(r)

	for {
		token, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}

		switch t := token.(type) {
		case xml.StartElement:
			name := t.Name.Local

			// Inside a note or title, only the text and the nesting depth matter.
			if p.skipDepth > 0 {
				p.skipDepth++
				continue
			}

			switch name {
			case "osisText":
				p.idWork = osisAttr(t, "osisIDWork")
			case "work":
				var work osisWork
				if err := d.DecodeElement(&work, &t); err != nil {
					return nil, err
				}
				p.addWork(work)
			case "div":
				if osisAttr(t, "type") == "book" {
					p.book(osisAttr(t, "osisID"))
				}
			case "chapter":
				p.closeVerse()
				if osisAttr(t, "eID") == "" {
					p.startChapter(osisID(t))
				}
			case "verse":
				p.closeVerse()
				if osisAttr(t, "eID") == "" {
					if err := p.startVerse(osisID(t)); err != nil {
						return nil, err
					}
					p.verseMilestone = osisAttr(t, "sID") != ""
				}
			default:
				if p.verseOpen && osisSkipped[name] {
					p.skipDepth = 1
					p.inNote = name == "note"
					p.note.Reset()
					p.noteMarker = osisAttr(t, "n")
					p.noteOffset = p.text.Len()
				} else if osisBreaks[name] {
					p.text.WriteByte(' ')
				}
			}

		case xml.EndElement:
			name := t.Name.Local

			if p.skipDepth > 0 {
				p.skipDepth--
				if p.skipDepth == 0 && p.inNote {
					p.closeNote()
				}
				continue
			}

			switch name {
			case "chapter":
				// The end of a milestone element says nothing about the chapter's end.
				if !p.verseMilestone {
					p.closeVerse()
				}
			case "verse":
				if !p.verseMilestone {
					p.closeVerse()
				}
			default:
				if osisBreaks[name] {
					p.text.WriteByte(' ')
				}
			}

		case xml.CharData:
			if p.skipDepth > 0 {
				if p.inNote {
					p.note.Write(t)
				}
			} else if p.verseOpen {
				p.text.Write(t)
			}
		}
	}
	p.closeVerse()

	for _, number := range p.order {
		p.b.Books = append(p.b.Books, *p.books[number])
	}
	p.b.SortBooks()
	return p.b, nil
}

// osisParser holds the state of an OSIS import.
type osisParser struct {
	b      *bible.Bible
	books  map[int]*bible.Book // by book number, until the import is finished
	order  []int               // book numbers in the order they were found
	idWork string
	work   bool // a <work> header has been used

	// the verse being read
	verseOpen      bool
	verseMilestone bool
	verseBook      *bible.Book
	verseChapter   int
	verseNumber    int
	text           strings.Builder
	footnotes      []osisNote

	// the note or title being skipped
	skipDepth  int
	inNote     bool
	note       strings.Builder
	noteMarker string
	noteOffset int
}

// osisNote is a footnote and its byte offset in the unprocessed verse text.
type osisNote struct {
	marker string
	text   string
	offset int
}

// addWork takes the translation's metadata from a <work> header. The first
// header is used unless a later one is the work named by osisIDWork.
func (p *osisParser) addWork(work osisWork) {
	named := p.idWork != "" && work.OsisWork == p.idWork
	if p.work && !named {
		return
	}
	p.work = true
	p.b.Version = bible.Version{
		Name:      strings.TrimSpace(work.Title),
		Abbrev:    work.OsisWork,
		Publisher: strings.TrimSpace(work.Publisher),
		Copyright: strings.TrimSpace(work.Rights),
		Language:  strings.TrimSpace(work.Language),
	}
}

// book returns the book for an OSIS book ID, adding it when it is missing.
// It returns nil for a book outside the Protestant canon.
func (p *osisParser) book(id string) *bible.Book {
	data, ok := bible.LookupBook(id)
	if !ok {
		return nil
	}
	if book, ok := p.books[data.BookNumber]; ok {
		return book
	}
	book := &bible.Book{Number: data.BookNumber, Name: data.Name}
	p.books[data.BookNumber] = book
	p.order = append(p.order, data.BookNumber)
	return book
}

// chapter returns a chapter of a book, adding it when it is missing.
func (p *osisParser) chapter(book *bible.Book, number int) *bible.Chapter {
	chapter := book.GetChapterOrCreate(number)
	if chapter.Name == "" {
		chapter.Name = book.Name + " " + strconv.Itoa(number)
	}
	return chapter
}

// startChapter adds the chapter named by an osisID such as "Gen.1".
func (p *osisParser) startChapter(id string) {
	parts := strings.Split(id, ".")
	if len(parts) < 2 {
		return
	}
	number, err := strconv.Atoi(parts[len(parts)-1])
	if err != nil {
		return
	}
	if book := p.book(parts[0]); book != nil {
		p.chapter(book, number)
	}
}

// startVerse opens the verse named by an osisID such as "Gen.1.1".
func (p *osisParser) startVerse(id string) error {
	parts := strings.Split(id, ".")
	if len(parts) < 3 {
		return fmt.Errorf("osis: invalid verse osisID %q", id)
	}
	book := p.book(parts[0])
	if book == nil {
		return nil
	}
	chapter, err := strconv.Atoi(parts[len(parts)-2])
	if err != nil {
		return fmt.Errorf("osis: invalid verse osisID %q", id)
	}
	verse, err := strconv.Atoi(parts[len(parts)-1])
	if err != nil {
		return fmt.Errorf("osis: invalid verse osisID %q", id)
	}

	p.verseOpen = true
	p.verseBook = book
	p.verseChapter = chapter
	p.verseNumber = verse
	p.text.Reset()
	p.footnotes = nil
	return nil
}

// closeNote ends the note being read and keeps it as a footnote.
func (p *osisParser) closeNote() {
	p.inNote = false
	text := osisCollapse(p.note.String())
	if text == "" {
		return
	}
	p.footnotes = append(p.footnotes, osisNote{marker: p.noteMarker, text: text, offset: p.noteOffset})
}

// closeVerse stores the verse being read, if there is one.
func (p *osisParser) closeVerse() {
	if !p.verseOpen {
		return
	}
	p.verseOpen = false
	p.verseMilestone = false

	raw := p.text.String()
	chapter := p.chapter(p.verseBook, p.verseChapter)
	verse := chapter.GetVerse(p.verseNumber)
	if verse == nil {
		chapter.Verses = append(chapter.Verses, bible.Verse{Number: p.verseNumber})
		verse = &chapter.Verses[len(chapter.Verses)-1]
	}

	// A verse written in several pieces is joined with a space.
	shift := 0
	text := osisCollapse(raw)
	if verse.Text != "" && text != "" {
		shift = utf8.RuneCountInString(verse.Text) + 1
		verse.Text += " " + text
	} else if text != "" {
		verse.Text = text
	} else {
		shift = utf8.RuneCountInString(verse.Text)
	}

	for _, note := range p.footnotes {
		position := shift + utf8.RuneCountInString(osisCollapse(raw[:note.offset]))
		verse.Footnotes = append(verse.Footnotes, bible.Footnote{
			Marker: note.marker,
			Text:   note.text,
			Start:  position,
			End:    position,
		})
	}
	p.footnotes = nil
}

// osisCollapse trims text and replaces each run of white space with one space.
func osisCollapse(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

// osisAttr returns the value of an attribute, or "" when it is not set.
func osisAttr(element xml.StartElement, name string) string {
	for _, attr := range element.Attr {
		if attr.Name.Local == name {
			return attr.Value
		}
	}
	return ""
}

// osisID returns the first ID of an element, from its osisID or its sID.
func osisID(element xml.StartElement) string {
	id := osisAttr(element, "osisID")
	if id == "" {
		id = osisAttr(element, "sID")
	}
	if fields := strings.Fields(id); len(fields) > 0 {
		return fields[0]
	}
	return ""
}

// Open an OSIS file, parse it, and return a Bible object
func NewOsisImporter() Importer {
	return &Osis{}
}
