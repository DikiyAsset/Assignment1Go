package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("\n==========Dikiy==========")
		fmt.Println("1. Library")
		fmt.Println("2. Shapes")
		fmt.Println("3. Company")
		fmt.Println("4. Bank")
		fmt.Println("0. Exit")
		fmt.Print("Choose an option: ")

		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				fmt.Println("Input error:", err)
			}
			return
		}
		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			fmt.Println("Library Management System")
		case "2":
			fmt.Println("Shapes & Interfaces")
		case "3":
			fmt.Println("Employee Management System")
		case "4":
			fmt.Println("Bank Account Simulation")
		case "0":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid!")
		}
	}
}
