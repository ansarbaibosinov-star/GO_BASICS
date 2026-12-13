package library

import (
	"bufio"
	"fmt"
	"strings"
)

// RunMenu starts the library menu.
func RunMenu(scanner *bufio.Scanner) {
	lib := NewLibrary()

	for {
		fmt.Println("\n===== LIBRARY =====")
		fmt.Println("1. Add book")
		fmt.Println("2. Borrow book")
		fmt.Println("3. Return book")
		fmt.Println("4. List available books")
		fmt.Println("0. Back to main menu")
		fmt.Print("Choose: ")

		if !scanner.Scan() {
			return
		}

		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			fmt.Print("Enter book ID: ")
			if !scanner.Scan() {
				return
			}
			id := strings.TrimSpace(scanner.Text())

			fmt.Print("Enter book title: ")
			if !scanner.Scan() {
				return
			}
			title := strings.TrimSpace(scanner.Text())

			fmt.Print("Enter author: ")
			if !scanner.Scan() {
				return
			}
			author := strings.TrimSpace(scanner.Text())

			book := Book{
				ID:         id,
				Title:      title,
				Author:     author,
				IsBorrowed: false,
			}

			err := lib.AddBook(book)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added successfully!")
			}

		case "2":
			fmt.Print("Enter book ID: ")
			if !scanner.Scan() {
				return
			}

			id := strings.TrimSpace(scanner.Text())

			err := lib.BorrowBook(id)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed successfully!")
			}

		case "3":
			fmt.Print("Enter book ID: ")
			if !scanner.Scan() {
				return
			}

			id := strings.TrimSpace(scanner.Text())

			err := lib.ReturnBook(id)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned successfully!")
			}

		case "4":
			books := lib.ListAvailableBooks()

			if len(books) == 0 {
				fmt.Println("No available books.")
			} else {
				fmt.Println("\nAvailable books:")

				for _, book := range books {
					fmt.Printf(
						"ID: %s | Title: %s | Author: %s\n",
						book.ID,
						book.Title,
						book.Author,
					)
				}
			}

		case "0":
			return

		default:
			fmt.Println("Invalid choice. Try again.")
		}
	}
}
