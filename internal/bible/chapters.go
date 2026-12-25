package bible

// Chapters lists every chapter in order, from Genesis 1 to Revelation 22.
var Chapters = listChapters()

func listChapters() []Chapter {
	var list []Chapter

	for _, book := range Books {
		for number := 1; number <= book.Chapters; number++ {
			list = append(list, Chapter{Book: book, Number: number})
		}
	}

	return list
}

// chaptersByName holds each chapter by its note's name, such as "genesis-11".
var chaptersByName = indexChapters()

func indexChapters() map[string]Chapter {
	index := make(map[string]Chapter, len(Chapters))
	for _, chapter := range Chapters {
		index[chapter.String()] = chapter
	}

	return index
}
