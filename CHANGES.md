# 1.2.0
- OSIS import keeps 1 Samuel, 2 Samuel, 1 Kings, 2 Kings, Ecclesiastes, and Philemon, and copies publisher, copyright, and language
- `ParseReference` returns errors for unknown books, missing chapters, missing verses, and reversed ranges
- `Psalm` is accepted as a name for Psalms
- `GetVerse` returns the stored verse, so edits persist
- `Unload` removes the translation from the loaded list
- Books are ordered by book number after load
- Removed the workflow that published the README to solafide-dev.github.io
- Tests run on Go 1.27

# 1.1.1
- Added additional meta data to bible objects
# 1.1.0
- Added ability to load bibles from bible.Bible objects with `GoBible.LoadObject()` method
- Added `bible.Bible.ToJSON()` method to convert a bible.Bible object to JSON

# 1.0.0
- Initial Release
