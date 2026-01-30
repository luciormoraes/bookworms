package main

import (
	"encoding/json"
	"os"
	"sort"
)

type Bookworm struct {
	Name  string `json:"name"`
	Books []Book `json:"books"`
}

type Book struct {
	Author string `json:"author"`
	Title  string `json:"title"`
}

// loadBookworms reads the file and returns the list of bookworms,
// and their beloved books, found therein.
func loadBookworms(filePath string) ([]Bookworm, error) {

	// Open file
	f, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	// Initialize the type in which the file will be decoded.
	var bookworms []Bookworm

	//  Decode the file and store the content in the value bookworms
	err = json.NewDecoder(f).Decode(&bookworms)

	if err != nil {
		return nil, err
	}

	return bookworms, nil
}

// booksCount registers all the books and their occurrences from the bookworms shelves.
func booksCount(bookworms []Bookworm) map[Book]uint {
	count := make(map[Book]uint)

	for _, bookworms := range bookworms {
		for _, book := range bookworms.Books {
			// If a bookworm has two copies, that counts as two.
			count[book]++
		}
	}
	return count
}

func findCommonBooks(bookworms []Bookworm) []Book {

	// List containing all the books that were read by at least 2 bookworms.
	var commonBooks []Book

	// Register all books on the shelves
	bookOnShelves := booksCount(bookworms)

	// Find books that were added to shelve more than once.
	for book, count := range bookOnShelves {
		if count > 1 {
			commonBooks = append(commonBooks, book)
		}
	}

	// Sort allows us to be deterministic, sorted alphabetically by authors and then by title.
	return sortBooks(commonBooks)
}

// sortBooks sorts the books by Author and then Title.
// func sortBooks(books []Book) []Book {
// 	sort.Slice(books, func(i, j int) bool {
// 		if books[i].Author != books[j].Author {
// 			return books[i].Author < books[j].Author
// 		}
// 		return books[i].Title < books[j].Title
// 	})
// 	return books
// }

// byAuthor is a list of Book. Defining a custom type to implement sort.Interface
type byAuthor []Book

// Len implements sort.Interface by returning the length of BookByAuthor.
func (b byAuthor) Len() int { return len(b) }

// Swap implements sort.Interface and swaps two books.
func (b byAuthor) Swap(i, j int) { b[i], b[j] = b[j], b[i] }

// Less implements sort.Interface and returns BookByAuthor sorted by Author and then Title.
func (b byAuthor) Less(i, j int) bool {
	if b[i].Author != b[j].Author {
		return b[i].Author < b[j].Author
	}
	return b[i].Title < b[j].Title
}

// sortBooks sorts the books by Author and then Title in alphabetical order.
func sortBooks(books []Book) []Book {
	sort.Sort(byAuthor(books))
	return books
}
