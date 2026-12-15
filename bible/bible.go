package bible

import (
	"encoding/json"
	"os"
	"sort"
)

// Bible is the main struct that holds all the data
type Bible struct {
	Version Version `json:"version"`
	Extra   Extra   `json:"extra"` // optional
	Books   []Book  `json:"books"`
}

// Version holds the name and abbreviation of the bible version
type Version struct {
	Name      string `json:"name"`
	Abbrev    string `json:"abbrev"`
	Publisher string `json:"publisher"`
	Copyright string `json:"copyright"`
	Language  string `json:"language"`
}

type Extra struct {
	Preface  string `json:"preface"`  // Markdown Preface
	Foreword string `json:"foreword"` // Markdown Foreword
	About    string `json:"about"`    // Markdown About
}

// GetBook returns a pointer to a Book struct by the name of the book, or nil
// when the translation has no such book. The name can be any name or
// abbreviation that LookupBook accepts. It is safe to call on a nil Bible.
func (b *Bible) GetBook(name string) *Book {
	if b == nil {
		return nil
	}

	// A book stored under exactly this name, which covers books outside the canon.
	for k := range b.Books {
		if b.Books[k].Name == name {
			return &b.Books[k]
		}
	}

	data, ok := LookupBook(name)
	if !ok {
		return nil
	}
	for k := range b.Books {
		if b.Books[k].Name == data.Name {
			return &b.Books[k]
		}
	}

	// Lookup by book number, for translations that store names in another language
	for k := range b.Books {
		if b.Books[k].Number == data.BookNumber {
			return &b.Books[k]
		}
	}

	return nil
}

// AddBook appends a book that is not part of the biblical canon. Its number is
// one above the highest book number in use, and never one of the 66 numbers of
// the Protestant canon. The pointer stops being valid when another book is added.
func (b *Bible) AddBook(name string) *Book {
	// find the highest book number
	max := 0
	for _, book := range BooksTable {
		if book.BookNumber > max {
			max = book.BookNumber
		}
	}
	for _, book := range b.Books {
		if book.Number > max {
			max = book.Number
		}
	}
	b.Books = append(b.Books, Book{
		Number: max + 1,
		Name:   name,
	})
	return &b.Books[len(b.Books)-1]
}

// SortBooks orders books by their canonical book number.
func (b *Bible) SortBooks() {
	sort.SliceStable(b.Books, func(i, j int) bool {
		return b.Books[i].Number < b.Books[j].Number
	})
}

// GetName returns the translation's name, such as "King James Version".
func (b *Bible) GetName() string {
	return b.Version.Name
}

// GetAbbrev returns the translation's abbreviation, such as "KJV".
func (b *Bible) GetAbbrev() string {
	return b.Version.Abbrev
}

// ToJSON returns the translation as indented Gobible JSON.
func (b *Bible) ToJSON() (string, error) {
	file, err := json.MarshalIndent(b, "", " ")
	if err != nil {
		return "", err
	}
	return string(file), nil
}

// Save writes the translation to a file as indented Gobible JSON.
func (b *Bible) Save(fileName string) error {
	file, err := json.MarshalIndent(b, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(fileName, file, 0644)
}
