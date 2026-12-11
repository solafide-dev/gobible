# Go Bible

Gobible is a library for interacting with the Bible in Go.

## Bible Formats

Gobible reads and writes a JSON format, and it can import other formats into that structure.

### Supported Formats

- Gobible JSON [Example](https://raw.githubusercontent.com/solafide-dev/gobible/master/data/KJV.json)
- OSIS XML [Example](https://raw.githubusercontent.com/solafide-dev/gobible/master/data/WEB.xml)

`data/KJV.json` is the King James Version. `data/WEB.xml` is the World English Bible. Both are public domain.

Some features of other formats are not represented in the Gobible JSON structure. The OSIS importer reads container `<verse>` elements, which is the form used by the bundled World English Bible.

## Usage

### Initialization

```go
// Initialize an empty GoBible object
b := NewGoBible()

// Load a GoBible formatted JSON file
err := b.Load("KJV.json")

// Load an alternate supported format
err = b.LoadFormat("WEB.xml", "osis")
```

### Interacting with Individual Translations

```go
kjv, err := b.GetTranslation("KJV")
if err != nil {
    panic(err)
}

verse := kjv.GetBook("Genesis").GetChapter(1).GetVerse(1)
fmt.Println("Genesis 1:1 - " + verse.Text)
// Genesis 1:1 - In the beginning God created the heaven and the earth.
```

You can also generate GoBible JSON from another format:

```go
b := NewGoBible()
err := b.LoadFormat("WEB.xml", "osis")
if err != nil {
    panic(err)
}

goBibleJSON, err := b.GetBibleJSON("WEB")
if err != nil {
    panic(err)
}
os.WriteFile("WEB.json", []byte(goBibleJSON), 0644)
```

### Interacting by Reference

When more than one translation is loaded, the first one loaded is the default.

```go
// Examples of some valid references:
//   John 3:16
//   John 3:16-18
//   1 Cor 1:2-5
//   1 Cor 1:2-2:5
//   Psalm 23:1
// You can also tag the translation at the end of the reference
//   John 3:16 WEB
//   John 3:16 KJV

refs, err := b.ParseReference("Gen 1:31-2:1")
if err != nil {
    panic(err)
}
for _, r := range refs {
    fmt.Printf("%s %d:%d %s\n", r.Book, r.Chapter, r.Verse, r.VerseRef.Text)
}
// Genesis 1:31 God saw everything that he had made, and, behold, it was very good. There was evening and there was morning, the sixth day.
// Genesis 2:1 The heavens and the earth were finished, and all the host of them.
```
