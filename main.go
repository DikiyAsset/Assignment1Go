package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"assignment1/company"
	"assignment1/library"
)

var scanner = bufio.NewScanner(os.Stdin)

func readInput(message string) string {
	fmt.Print(message)
	if scanner.Scan() {
		return strings.TrimSpace(scanner.Text())
	}
	return ""
}

func libraryMenu(lib *library.Library) {
	for {
		fmt.Println("\n===== Library =====")
		fmt.Println("1. Add Book")
		fmt.Println("2. Borrow Book")
		fmt.Println("3. Return Book")
		fmt.Println("4. List Available Books")
		fmt.Println("0. Back")

		choice := readInput("Choose the option: ")

		switch choice {
		case "1":
			id := readInput("Book ID: ")
			title := readInput("Title: ")
			author := readInput("Author: ")

			err := lib.AddBook(library.Book{
				ID:     id,
				Title:  title,
				Author: author,
			})

			if err != nil {
				fmt.Println("Error ", err)
			} else {
				fmt.Println("Book added!")
			}

		case "2":
			id := readInput("Enter Book ID  ")

			if err := lib.BorrowBook(id); err != nil {
				fmt.Println("Error ", err)
			} else {
				fmt.Println("Book borrowed nice!")
			}

		case "3":
			id := readInput("Enter Book ID: ")

			if err := lib.ReturnBook(id); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned!")
			}

		case "4":
			books := lib.ListAvailableBooks()

			if len(books) == 0 {
				fmt.Println("No books.")
			} else {
				for _, book := range books {
					fmt.Printf("ID: %s | Title: %s | Author: %s\n",
						book.ID, book.Title, book.Author)
				}
			}

		case "0":
			return

		default:
			fmt.Println("Invalid")
		}
	}
}

func companyMenu(c *company.Company) {
	for {
		fmt.Println("\n===== Company =====")
		fmt.Println("1. Add Full Time Employee")
		fmt.Println("2. Add Part Time Employee")
		fmt.Println("3. List Employees")
		fmt.Println("0. Back")

		choice := readInput("Choose option: ")

		switch choice {
		case "1":
			idText := readInput("Employee ID ")
			id, err := strconv.ParseUint(idText, 10, 64)

			if err != nil {
				fmt.Println("Wrong ID")
				continue
			}

			name := readInput("Name: ")

			salaryText := readInput("Month Salary: ")
			salary, err := strconv.ParseFloat(salaryText, 64)

			if err != nil {
				fmt.Println("Invalid salary")
				continue
			}

			employee := company.FullTimeEmployee{
				ID:            id,
				Name:          name,
				MonthlySalary: salary,
			}

			if err := c.AddEmployee(id, employee); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Employee added")
			}

		case "2":
			idText := readInput("Employee ID: ")
			id, err := strconv.ParseUint(idText, 10, 64)

			if err != nil {
				fmt.Println("wrong ID")
				continue
			}

			name := readInput("Employee Name: ")

			rateText := readInput("Hour Rate: ")
			rate, err := strconv.ParseFloat(rateText, 64)

			if err != nil {
				fmt.Println("Invalid hour rate!")
				continue
			}

			hoursText := readInput("Hours Worked: ")
			hours, err := strconv.ParseFloat(hoursText, 64)

			if err != nil {
				fmt.Println("Invalid hours!")
				continue
			}

			employee := company.PartTimeEmployee{
				ID:          id,
				Name:        name,
				HourlyRate:  rate,
				HoursWorked: hours,
			}

			if err := c.AddEmployee(id, employee); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Employee added !")
			}

		case "3":
			c.ListEmployees()

		case "0":
			return

		default:
			fmt.Println("Invalid option")
		}
	}
}

func main() {
	lib := library.NewLibrary()
	comp := company.NewCompany()

	for {
		fmt.Println("\n========== Dikiy ==========")
		fmt.Println("1. Library")
		fmt.Println("2. Shapes")
		fmt.Println("3. Company")
		fmt.Println("4. Bank")
		fmt.Println("0. Exit")

		choice := readInput("Choose an option: ")

		switch choice {
		case "1":
			libraryMenu(lib)

		case "2":
			fmt.Println("Not ready yet.")

		case "3":
			companyMenu(comp)

		case "4":
			fmt.Println("Not ready yet.")

		case "0":
			fmt.Println("Goodbye!")
			return

		default:
			fmt.Println("Invalid option!")
		}
	}
}
