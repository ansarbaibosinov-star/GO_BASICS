package library

import "fmt"

// Book represents one book.
type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}

// Library stores books.
type Library struct {
	books map[string]Book
}

// NewLibrary creates an empty library.
func NewLibrary() *Library {
	return &Library{
		books: make(map[string]Book),
	}
}

// AddBook adds a new book.
func (l *Library) AddBook(book Book) error {
	if book.ID == "" || book.Title == "" || book.Author == "" {
		return fmt.Errorf("book fields cannot be empty")
	}

	if _, exists := l.books[book.ID]; exists {
		return fmt.Errorf("book with ID %s already exists", book.ID)
	}

	l.books[book.ID] = book

	return nil
}

// BorrowBook borrows a book by ID.
func (l *Library) BorrowBook(id string) error {
	book, exists := l.books[id]

	if !exists {
		return fmt.Errorf("book not found")
	}

	if book.IsBorrowed {
		return fmt.Errorf("book is already borrowed")
	}

	book.IsBorrowed = true
	l.books[id] = book

	return nil
}

// ReturnBook returns a borrowed book.
func (l *Library) ReturnBook(id string) error {
	book, exists := l.books[id]

	if !exists {
		return fmt.Errorf("book not found")
	}

	if !book.IsBorrowed {
		return fmt.Errorf("book is not borrowed")
	}

	book.IsBorrowed = false
	l.books[id] = book

	return nil
}

// ListAvailableBooks returns all available books.
func (l *Library) ListAvailableBooks() []Book {
	var available []Book

	for _, book := range l.books {
		if !book.IsBorrowed {
			available = append(available, book)
		}
	}

	return available
}
