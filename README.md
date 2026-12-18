# DikiyAsset - Go Assignment 1

## Project Description

This project is a console-based application written in Go. It demonstrates basic Go programming concepts, including structures, methods, interfaces, maps, error handling, and packages.

The application has four main sections:
- Library Management System
- Shapes and Interfaces
- Company Employee Management
- Bank Account Simulation

## Project Structure

```text
Assignment1Go/
├── main.go
├── go.mod
├── library/
│   └── library.go
├── company/
│   └── company.go
├── shapes/
│   └── shapes.go
├── bank/
│   └── bank.go
├── README.md
├── DECISIONS.md
└── AI_USAGE.md
```

## Implemented Features

### Library
- Add new books.
- Borrow books.
- Return books.
- Display available books.
- Check duplicate book IDs and handle errors.

### Company
- Add full-time employees.
- Add part-time employees.
- Store employees using a map.
- Display employee information.
- Check duplicate employee IDs.

### Shapes
- Calculate the area of different shapes.
- Calculate the perimeter of different shapes.
- Implement a common Shape interface.
- Support Rectangle, Circle, Square, and Triangle.
- Use Heron's formula to calculate triangle area.

### Bank
- Create a bank account.
- Deposit money.
- Withdraw money.
- Check account balance.
- Display transaction history.
- Validate transactions and handle errors.

## Requirements

- Go 1.22 or newer.

## How to Run

1. Download or clone the project.
2. Open the project folder in a terminal.
3. Run the application:

```bash
go run .
```

## Technologies

- Go (Golang)
- Go standard library
- Git and GitHub

## Author

DikiyAsset