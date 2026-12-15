package gobible

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseReference(t *testing.T) {
	b := NewGoBible()
	b.LoadFormat("data/WEB.xml", "osis")

	// Test a valid reference
	r, err := b.ParseReference("Genesis 1:1-3")
	assert.Nil(t, err)
	assert.Equal(t, 3, len(r))
	assert.Equal(t, "Genesis", r[2].Book)
	assert.Equal(t, 1, r[2].Chapter)
	assert.Equal(t, 3, r[2].Verse)

	// Test a valid reference
	r, err = b.ParseReference("Genesis 1:1-2:3")
	assert.Nil(t, err)
	assert.Equal(t, 34, len(r))
	assert.Equal(t, "Genesis", r[33].Book)
	assert.Equal(t, 2, r[33].Chapter)
	assert.Equal(t, 3, r[33].Verse)
	assert.Equal(t, 1, r[4].Chapter)
	assert.Equal(t, 5, r[4].Verse)

	// Test a valid reference
	r, err = b.ParseReference("1 Corinthians 1:2")
	assert.Nil(t, err)
	assert.Equal(t, 1, len(r))
	assert.Equal(t, "1 Corinthians", r[0].Book)
	assert.Equal(t, 1, r[0].Chapter)
	assert.Equal(t, 2, r[0].Verse)

}

func TestParseReferenceVersion(t *testing.T) {
	b := NewGoBible()

	_, err := b.ParseReference("Genesis 1:1")
	if assert.NotNil(t, err) {
		assert.Contains(t, err.Error(), "no bibles loaded")
	}

	err = b.LoadFormat("data/WEB.xml", "osis")
	assert.Nil(t, err)
	err = b.Load("data/KJV.json")
	assert.Nil(t, err)

	// Test a valid reference
	r, err := b.ParseReference("Genesis 1:1")
	assert.Nil(t, err)
	assert.Equal(t, 1, len(r))
	assert.Equal(t, "Genesis", r[0].Book)
	assert.Equal(t, 1, r[0].Chapter)
	assert.Equal(t, 1, r[0].Verse)
	assert.Equal(t, "WEB", r[0].Translation)
	assert.Equal(t, "In the beginning God created the heavens and the earth.", r[0].VerseRef.Text)

	// Test a valid reference with a translation
	r, err = b.ParseReference("Genesis 1:1 KJV")
	assert.Nil(t, err)
	assert.Equal(t, 1, len(r))
	assert.Equal(t, "Genesis", r[0].Book)
	assert.Equal(t, 1, r[0].Chapter)
	assert.Equal(t, 1, r[0].Verse)
	assert.Equal(t, "KJV", r[0].Translation)
	assert.Equal(t, "In the beginning God created the heaven and the earth.", r[0].VerseRef.Text)

	// A translation tag is not case-sensitive
	r, err = b.ParseReference("Genesis 1:1 kjv")
	assert.Nil(t, err)
	assert.Equal(t, "KJV", r[0].Translation)

	// Test a reference with a translation that is not loaded
	r, err = b.ParseReference("Genesis 1:1 ASV")
	assert.Nil(t, r)
	assert.ErrorIs(t, err, ErrBibleNotFound)
	assert.Contains(t, err.Error(), "ASV")

	r, err = b.ParseReference("Genesis 1:1")
	assert.Nil(t, err)
	s := r[0].String()
	assert.Equal(t, "In the beginning God created the heavens and the earth. - Genesis 1:1 WEB", s)
}

func TestParseReferenceBad(t *testing.T) {
	b := NewGoBible()
	err := b.Load("data/KJV.json")
	assert.Nil(t, err)

	// Test a bad reference
	_, err = b.ParseReference("Genesis 1:1:1")
	assert.ErrorIs(t, err, ErrInvalidReference)

	// Test a bad reference
	_, err = b.ParseReference("Genesis")
	if assert.NotNil(t, err) {
		assert.Contains(t, err.Error(), "invalid reference format")
	}

	// Test a bad reference
	_, err = b.ParseReference("Genesis 1:B")
	assert.ErrorIs(t, err, ErrInvalidReference)

	// Test a bad reference
	_, err = b.ParseReference("Genesis A:2")
	if assert.NotNil(t, err) {
		assert.Contains(t, err.Error(), "invalid reference format")
	}

	// Test a bad reference
	_, err = b.ParseReference("Genesis 1:2-")
	assert.ErrorIs(t, err, ErrInvalidReference)

	// Test a bad reference
	_, err = b.ParseReference("Genesis 3.5-2.3")
	assert.ErrorIs(t, err, ErrInvalidReference)

	// Test a bad reference
	_, err = b.ParseReference("Genesis B:B")
	if assert.NotNil(t, err) {
		assert.Contains(t, err.Error(), "invalid reference format")
	}

	_, err = b.ParseReference("Genesis 1:10-2")
	if assert.NotNil(t, err) {
		assert.Contains(t, err.Error(), "start verse greater than end verse")
	}

	_, err = b.ParseReference("NotABook 1:1")
	if assert.NotNil(t, err) {
		assert.Contains(t, err.Error(), "book not found")
	}

	_, err = b.ParseReference("Genesis 99:1")
	if assert.NotNil(t, err) {
		assert.Contains(t, err.Error(), "chapter not found")
	}

	refs, err := b.ParseReference("Genesis 1:1 ")
	assert.Nil(t, err)
	assert.Equal(t, 1, len(refs))

	refs, err = b.ParseReference("Psalm 23:1")
	assert.Nil(t, err)
	assert.Equal(t, "Psalms", refs[0].Book)
	assert.Equal(t, 23, refs[0].Chapter)
	assert.Equal(t, 1, refs[0].Verse)
	assert.NotNil(t, refs[0].VerseRef)
}

func loadBoth(t *testing.T) *GoBible {
	t.Helper()
	g := NewGoBible()
	assert.Nil(t, g.Load("data/KJV.json"))
	assert.Nil(t, g.Load("data/WEB.xml"))
	return g
}

func TestParseReferenceForms(t *testing.T) {
	g := loadBoth(t)

	tests := []struct {
		reference string
		count     int
		label     string
	}{
		{"John 3:16", 1, "John 3:16 KJV"},
		{"John 3:16-18", 3, "John 3:16-18 KJV"},
		{"1 Cor 1:2-2:5", 35, "1 Corinthians 1:2-31, 2:1-5 KJV"},
		{"John 3", 36, "John 3:1-36 KJV"},
		{"Gen 1-2", 56, "Genesis 1:1-31, 2:1-25 KJV"},
		{"Gen 1-2:3", 34, "Genesis 1:1-31, 2:1-3 KJV"},
		{"John 3:16,18", 2, "John 3:16, 18 KJV"},
		{"John 3:16, 18", 2, "John 3:16, 18 KJV"},
		{"John 3:16-18,20; 4:1", 5, "John 3:16-18, 20, 4:1 KJV"},
		{"Gen 1,3", 55, "Genesis 1:1-31, 3:1-24 KJV"},
		{"John 3:16;4", 55, "John 3:16, 4:1-54 KJV"},
		{"John 3:16–18", 3, "John 3:16-18 KJV"},
		{"John 3:16—18", 3, "John 3:16-18 KJV"},
		{"John 3:16 - 18", 3, "John 3:16-18 KJV"},
		{"John 3:16 - 18 WEB", 3, "John 3:16-18 WEB"},
		{"  john   3:16   web ", 1, "John 3:16 WEB"},
		{"Jude 5", 1, "Jude 1:5 KJV"},
		{"Jude 5-7", 3, "Jude 1:5-7 KJV"},
		{"Jude 5,7", 2, "Jude 1:5, 7 KJV"},
		{"Jude 1:5", 1, "Jude 1:5 KJV"},
		{"Jude 1", 25, "Jude 1:1-25 KJV"},
		{"3 John 14", 1, "3 John 1:14 KJV"},
		{"1 Chr 1:1", 1, "1 Chronicles 1:1 KJV"},
		{"1 Chron 1:1", 1, "1 Chronicles 1:1 KJV"},
		{"1 Ki 1:1", 1, "1 Kings 1:1 KJV"},
		{"II Kings 1:1", 1, "2 Kings 1:1 KJV"},
		{"2nd Kings 1:1", 1, "2 Kings 1:1 KJV"},
		{"Song of Songs 1:1", 1, "Song of Solomon 1:1 KJV"},
		{"Revelations 22:21", 1, "Revelation 22:21 KJV"},
	}
	for _, test := range tests {
		refs, err := g.ParseReference(test.reference)
		if assert.Nil(t, err, test.reference) {
			assert.Equal(t, test.count, len(refs), test.reference)
			assert.Equal(t, test.label, refs.Label(), test.reference)
			for _, ref := range refs {
				assert.NotNil(t, ref.VerseRef, test.reference)
			}
		}
	}
}

func TestParseReferenceErrors(t *testing.T) {
	g := loadBoth(t)

	tests := []struct {
		reference string
		err       error
	}{
		{"", ErrInvalidReference},
		{"Genesis", ErrInvalidReference},
		{"Song of Solomon", ErrInvalidReference},
		{"Genesis KJV", ErrInvalidReference},
		{"Genesis 1:1,", ErrInvalidReference},
		{"Genesis 1:1-2-3", ErrInvalidReference},
		{"Genesis ,1", ErrInvalidReference},
		{"Genesis 2:1-1:1", ErrInvalidReference},
		{"Genesis 2-1", ErrInvalidReference},
		{"John 3:16 ESV", ErrBibleNotFound},
		{"John 3 ESV", ErrBibleNotFound},
		{"NotABook 1:1", ErrBookNotFound},
		{"Genesis 51", ErrChapterNotFound},
		{"Genesis 50:26-51:1", ErrChapterNotFound},
		{"Genesis 0:1", ErrChapterNotFound},
		{"Genesis 1:0", ErrVerseNotFound},
		{"Genesis 1:32", ErrVerseNotFound},
		{"Genesis 1:30-40", ErrVerseNotFound},
		{"Jude 26", ErrVerseNotFound},
		{"3 John 14-15", ErrVerseNotFound},
	}
	for _, test := range tests {
		refs, err := g.ParseReference(test.reference)
		assert.Nil(t, refs, test.reference)
		assert.ErrorIs(t, err, test.err, test.reference)
	}

	var empty GoBible
	_, err := empty.ParseReference("Genesis 1:1")
	assert.ErrorIs(t, err, ErrNoBibles)
}

// A translation that leaves out a verse still answers ranges that cover it.
func TestParseReferenceOmittedVerse(t *testing.T) {
	g := NewGoBible()
	err := g.LoadString(`{"version": {"name": "Gaps", "abbrev": "GAP"}, "books": [
		{"number": 40, "name": "Matthew", "chapters": [
			{"number": 17, "name": "Matthew 17", "verses": [
				{"number": 19, "text": "a"}, {"number": 20, "text": "b"},
				{"number": 22, "text": "c"}, {"number": 23, "text": "d"}]},
			{"number": 18, "name": "Matthew 18", "verses": [
				{"number": 1, "text": "e"}]}]}]}`)
	assert.Nil(t, err)

	refs, err := g.ParseReference("Matt 17:20-22")
	assert.Nil(t, err)
	assert.Equal(t, "Matthew 17:20, 22 GAP", refs.Label())

	// The last verse of the chapter is 23, though only four verses are stored.
	refs, err = g.ParseReference("Matt 17:22-18:1")
	assert.Nil(t, err)
	assert.Equal(t, "c d e", refs.Text())

	refs, err = g.ParseReference("Matt 17")
	assert.Nil(t, err)
	assert.Equal(t, 4, len(refs))

	refs, err = g.ParseReference("Matt 17:20-21")
	assert.Nil(t, err)
	assert.Equal(t, 1, len(refs))

	_, err = g.ParseReference("Matt 17:21")
	assert.ErrorIs(t, err, ErrVerseNotFound)

	_, err = g.ParseReference("Matt 17:24")
	assert.ErrorIs(t, err, ErrVerseNotFound)
}

// A translation whose abbreviation starts with a digit can be used as a tag.
func TestParseReferenceDigitTranslation(t *testing.T) {
	g := loadBoth(t)
	assert.Nil(t, g.LoadString(`{"version": {"name": "KJV 1611", "abbrev": "1611"}, "books": [
		{"number": 1, "name": "Genesis", "chapters": [{"number": 1, "name": "Genesis 1", "verses": [{"number": 1, "text": "x"}]}]}]}`))

	refs, err := g.ParseReference("Genesis 1:1 1611")
	assert.Nil(t, err)
	assert.Equal(t, "1611", refs[0].Translation)
}

func TestReferencesText(t *testing.T) {
	g := loadBoth(t)

	refs, err := g.ParseReference("John 11:35")
	assert.Nil(t, err)
	assert.Equal(t, "Jesus wept.", refs.Text())
	assert.Equal(t, "John 11:35 KJV", refs.Label())
	assert.Equal(t, "Jesus wept. - John 11:35 KJV", refs.String())

	web, err := g.ParseReference("Gen 1:31-2:1 WEB")
	assert.Nil(t, err)
	assert.Equal(t, "Genesis 1:31, 2:1 WEB", web.Label())
	assert.Equal(t, web[0].VerseRef.Text+" "+web[1].VerseRef.Text, web.Text())

	both := append(References{}, refs...)
	both = append(both, web...)
	assert.Equal(t, "John 11:35 KJV; Genesis 1:31, 2:1 WEB", both.Label())

	assert.Equal(t, "", References{}.Text())
	assert.Equal(t, "", References{}.Label())
	assert.Equal(t, "", References{}.String())
}

func TestSearch(t *testing.T) {
	g := loadBoth(t)

	refs, err := g.Search("jesus wept")
	assert.Nil(t, err)
	if assert.Equal(t, 1, len(refs)) {
		assert.Equal(t, "John 11:35 KJV", refs.Label())
	}

	refs, err = g.Search("In the beginning God", "web", "KJV")
	assert.Nil(t, err)
	if assert.Equal(t, 2, len(refs)) {
		assert.Equal(t, "WEB", refs[0].Translation)
		assert.Equal(t, "KJV", refs[1].Translation)
	}

	refs, err = g.Search("zzzznotaword")
	assert.Nil(t, err)
	assert.Equal(t, 0, len(refs))

	_, err = g.Search("   ")
	assert.NotNil(t, err)

	_, err = g.Search("God", "ESV")
	assert.ErrorIs(t, err, ErrBibleNotFound)

	var empty GoBible
	_, err = empty.Search("God")
	assert.ErrorIs(t, err, ErrNoBibles)
}
