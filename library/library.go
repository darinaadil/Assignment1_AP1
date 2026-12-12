package library

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}

type Library struct {
	books map[string]Book
}

func NewLibrary() *Library {
	return &Library{
		books: make(map[string]Book),
	}
}

func (l *Library) AddBook(b Book) error {
	if l == nil {
		return fmt.Errorf("library is not initialized")
	}
	id := strings.TrimSpace(b.ID)
	if id == "" {
		return fmt.Errorf("book ID cannot be empty")
	}
	b.ID = id
	b.Title = strings.TrimSpace(b.Title)
	b.Author = strings.TrimSpace(b.Author)

	if _, exists := l.books[b.ID]; exists {
		return fmt.Errorf("book with ID %s already exists", b.ID)
	}

	l.books[b.ID] = b
	return nil
}

func (l *Library) BorrowBook(id string) error {
	if l == nil {
		return fmt.Errorf("library is not initialized")
	}
	cleanID := strings.TrimSpace(id)
	book, exists := l.books[cleanID]
	if !exists {
		return fmt.Errorf("book %s not found", cleanID)
	}
	if book.IsBorrowed {
		return fmt.Errorf("book %s is already borrowed", cleanID)
	}

	book.IsBorrowed = true
	l.books[cleanID] = book
	return nil
}

func (l *Library) ReturnBook(id string) error {
	if l == nil {
		return fmt.Errorf("library is not initialized")
	}
	cleanID := strings.TrimSpace(id)
	book, exists := l.books[cleanID]
	if !exists {
		return fmt.Errorf("book %s not found", cleanID)
	}
	if !book.IsBorrowed {
		return fmt.Errorf("book %s is not borrowed", cleanID)
	}

	book.IsBorrowed = false
	l.books[cleanID] = book
	return nil
}

func (l *Library) ListAvailableBooks() []Book {
	if l == nil {
		return nil
	}
	available := make([]Book, 0)
	for _, book := range l.books {
		if !book.IsBorrowed {
			available = append(available, book)
		}
	}
	return available
}

func readLine(reader *bufio.Reader, prompt string) (string, error) {
	fmt.Print(prompt)
	line, err := reader.ReadString('\n')
	if err != nil && len(strings.TrimSpace(line)) == 0 {
		return "", err
	}
	return strings.TrimSpace(line), nil
}

func RunMenu() {
	lib := NewLibrary()
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n--- Library ---")
		fmt.Println("1. Add book")
		fmt.Println("2. Borrow")
		fmt.Println("3. Return")
		fmt.Println("4. List available")
		fmt.Println("0. Back")

		choice, err := readLine(reader, "> ")
		if err != nil {
			fmt.Println("Error reading input:", err)
			continue
		}

		switch choice {
		case "1":
			id, err := readLine(reader, "ID: ")
			if err != nil {
				fmt.Println("Error reading ID:", err)
				continue
			}
			title, err := readLine(reader, "Title: ")
			if err != nil {
				fmt.Println("Error reading title:", err)
				continue
			}
			author, err := readLine(reader, "Author: ")
			if err != nil {
				fmt.Println("Error reading author:", err)
				continue
			}

			err = lib.AddBook(Book{
				ID:     id,
				Title:  title,
				Author: author,
			})
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added.")
			}

		case "2":
			id, err := readLine(reader, "ID: ")
			if err != nil {
				fmt.Println("Error reading ID:", err)
				continue
			}
			if err := lib.BorrowBook(id); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed.")
			}

		case "3":
			id, err := readLine(reader, "ID: ")
			if err != nil {
				fmt.Println("Error reading ID:", err)
				continue
			}
			if err := lib.ReturnBook(id); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned.")
			}

		case "4":
			books := lib.ListAvailableBooks()
			if len(books) == 0 {
				fmt.Println("No available books.")
				continue
			}
			for _, b := range books {
				fmt.Printf("- [%s] %s by %s\n", b.ID, b.Title, b.Author)
			}

		case "0":
			return

		default:
			fmt.Println("Invalid option, please try again.")
		}
	}
}
