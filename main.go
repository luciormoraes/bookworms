package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {

	var filePath string
	flag.StringVar(&filePath,
		"file",
		"testdata/bookworms.json",
		"Type the path for the file")
	flag.Parse()

	bookworms, err := loadBookworms(filePath)
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "failed to load bookworms: %s\n", err)
		os.Exit(1)
	}

	commonBooks := findCommonBooks(bookworms)

	fmt.Println("Here are the books in common:")
	displayBooks(commonBooks)
}

// displayBooks prints out the titles and authors of a list of books
func displayBooks(books []Book) {
	for _, book := range books {
		fmt.Println("-", book.Title, "by", book.Author)
	}
}
