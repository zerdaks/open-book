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
