package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"assignment1/bank"
	"assignment1/company"
	"assignment1/library"
	"assignment1/shapes"
)

var scanner = bufio.NewScanner(os.Stdin)

func readInput(message string) string {
	fmt.Print(message)
	if scanner.Scan() {
		return strings.TrimSpace(scanner.Text())
	}
	return ""
}

func readNumber(message string) float64 {
	for {
		value := readInput(message)
		number, err := strconv.ParseFloat(value, 64)

		if err == nil {
			return number
		}

		fmt.Println("Invalid number. Try again.")
	}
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
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added!")
			}

		case "2":
			id := readInput("Enter Book ID: ")

			if err := lib.BorrowBook(id); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed!")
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
			fmt.Println("Invalid option")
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
			idText := readInput("Employee ID: ")
			id, err := strconv.ParseUint(idText, 10, 64)

			if err != nil {
				fmt.Println("Wrong ID")
				continue
			}

			name := readInput("Name: ")
			salary := readNumber("Monthly Salary: ")

			employee := company.FullTimeEmployee{
				ID:            id,
				Name:          name,
				MonthlySalary: salary,
			}

			if err := c.AddEmployee(id, employee); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Employee added!")
			}

		case "2":
			idText := readInput("Employee ID: ")
			id, err := strconv.ParseUint(idText, 10, 64)

			if err != nil {
				fmt.Println("Wrong ID")
				continue
			}

			name := readInput("Employee Name: ")
			rate := readNumber("Hour Rate: ")
			hours := readNumber("Hours Worked: ")

			employee := company.PartTimeEmployee{
				ID:          id,
				Name:        name,
				HourlyRate:  rate,
				HoursWorked: hours,
			}

			if err := c.AddEmployee(id, employee); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Employee added!")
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

func bankMenu(b **bank.BankAccount) {
	for {
		fmt.Println("\n===== Bank =====")
		fmt.Println("1. Create Account")
		fmt.Println("2. Deposit")
		fmt.Println("3. Withdraw")
		fmt.Println("4. Check Balance")
		fmt.Println("5. List Transactions")
		fmt.Println("0. Back")

		choice := readInput("Choose option: ")

		switch choice {
		case "1":
			number := readInput("Account Number: ")
			name := readInput("Holder Name: ")
			balance := readNumber("Initial Balance: ")

			if balance < 0 {
				fmt.Println("Balance cannot be negative")
				continue
			}

			*b = bank.NewBankAccount(number, name, balance)
			fmt.Println("Account created!")

		case "2":
			if *b == nil {
				fmt.Println("Create an account first.")
				continue
			}

			amount := readNumber("Deposit amount: ")

			if err := (*b).Deposit(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Deposit successful!")
			}

		case "3":
			if *b == nil {
				fmt.Println("Create an account first.")
				continue
			}

			amount := readNumber("Withdraw amount: ")

			if err := (*b).Withdraw(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Withdrawal successful!")
			}

		case "4":
			if *b == nil {
				fmt.Println("Create an account first.")
				continue
			}

			fmt.Printf("Current balance: %.2f\n", (*b).GetBalance())

		case "5":
			if *b == nil {
				fmt.Println("Create an account first.")
				continue
			}

			(*b).ListTransactions()

		case "0":
			return

		default:
			fmt.Println("Invalid option")
		}
	}
}

func shapesMenu() {
	for {
		fmt.Println("\n===== Shapes =====")
		fmt.Println("1. Rectangle")
		fmt.Println("2. Circle")
		fmt.Println("3. Square")
		fmt.Println("4. Triangle")
		fmt.Println("0. Back")

		choice := readInput("Choose shape: ")

		var shape shapes.Shape

		switch choice {
		case "1":
			width := readNumber("Width: ")
			height := readNumber("Height: ")
			shape = shapes.Rectangle{Width: width, Height: height}

		case "2":
			radius := readNumber("Radius: ")
			shape = shapes.Circle{Radius: radius}

		case "3":
			side := readNumber("Side: ")
			shape = shapes.Square{Side: side}

		case "4":
			a := readNumber("Side A: ")
			b := readNumber("Side B: ")
			c := readNumber("Side C: ")

			if a <= 0 || b <= 0 || c <= 0 ||
				a+b <= c || a+c <= b || b+c <= a {
				fmt.Println("Invalid triangle sides.")
				continue
			}

			shape = shapes.Triangle{
				SideA: a,
				SideB: b,
				SideC: c,
			}

		case "0":
			return

		default:
			fmt.Println("Invalid option")
			continue
		}

		fmt.Printf("Shape: %T\n", shape)
		fmt.Printf("Area: %.2f\n", shape.Area())
		fmt.Printf("Perimeter: %.2f\n", shape.Perimeter())
	}
}

func main() {
	lib := library.NewLibrary()
	comp := company.NewCompany()
	var account *bank.BankAccount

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
			shapesMenu()

		case "3":
			companyMenu(comp)

		case "4":
			bankMenu(&account)

		case "0":
			fmt.Println("Goodbye!")
			return

		default:
			fmt.Println("Invalid option!")
		}
	}
}
