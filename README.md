# AP1 Assignment 1 – Go Basics

## 1. Project Description


The purpose of this assignment is to practice the basic concepts of Go programming:

- Packages
- Structs
- Methods
- Interfaces
- Maps
- Slices
- Loops
- Error handling
- Pointer receivers

The project contains four main packages:

- `library` – Library Management System
- `shapes` – Shapes and Interfaces
- `company` – Employee Management System
- `bank` – Bank Account Simulation

The `main.go` file provides a top-level menu that allows the user to select and run each exercise.

## 2. Project Structure

```text
LearnGO/
│
├── go.mod
├── main.go
│
├── library/
│   ├── library.go
│   └── menu.go
│
├── shapes/
│   └── shapes.go
│
├── company/
│   ├── company.go
│   └── menu.go
│
├── bank/
│   ├── bank.go
│   └── menu.go
│
├── loan/
│   └── loan.go
│
├── README.md
├── DECISIONS.md
├── AI_USAGE.md
└── .git/
```

## 3. How to Run

```bash
go run .
```

The main menu displays:

```text
1.Library
2.Shapes
3.Company
4.Bank
0.Exit
Choice:
```

Enter a number to select an exercise.

Enter `0` to exit the application.

After finishing an exercise, the program returns to the main menu.

## 4. Exercise 1 – Library Management System

**Package:** `library`

This package manages a collection of books using structs, maps and methods.

### Book Struct

The `Book` struct contains:

- `ID` – book identifier.
- `Title` – book title.
- `Author` – book author.
- `IsBorrowed` – indicates whether the book is borrowed.

The `Library` struct stores books in a `map[string]Book`, where the book ID is used as the key.

### Main Methods

| Method | Description |
|---|---|
| `NewLibrary()` | Creates a new library. |
| `AddBook(book Book)` | Adds a book and returns an error if the ID already exists. |
| `BorrowBook(id string)` | Borrows a book if it exists and is available. |
| `ReturnBook(id string)` | Returns a borrowed book. |
| `ListAvailableBooks()` | Returns books that are not borrowed. |

### Console Menu

1. Add book
2. Borrow book
3. Return book
4. List available books
0. Back to main menu

### Sample Session

```text
LIBRARY
1.Add book
2.Borrow book
3.Return book
4.List available books
0.Back to main menu

Choose: 1
Enter book ID: B1
Enter book title: The Go Programming Language
Enter author: Donovan
Book added successfully!

Choose: 4

Available books:
ID: B1 | Title: The Go Programming Language | Author: Donovan

Choose: 0
```

## 5. Exercise 2 – Shapes and Interfaces

**Package:** `shapes`

This package calculates the area and perimeter of different geometric shapes using an interface.

### Shape Interface

The `Shape` interface contains two methods:

- `Area() float64`
- `Perimeter() float64`

### Shape Structs

The package contains four shapes:

- `Rectangle` – contains Width and Height.
- `Circle` – contains Radius.
- `Square` – contains Side.
- `Triangle` – contains A, B and C side lengths.

All four structs implement the `Shape` interface.

The triangle area is calculated using **Heron's formula**.

All shapes are stored in a `[]Shape` slice and processed using a `for range` loop.

The program prints each shape's type, area and perimeter with two decimal places.

### Sample Output

```text
Shape: shapes.Rectangle
Area: 15.00
Perimeter: 16.00

Shape: shapes.Circle
Area: 50.27
Perimeter: 25.13

Shape: shapes.Square
Area: 16.00
Perimeter: 16.00

Shape: shapes.Triangle
Area: 6.00
Perimeter: 12.00
```

## 6. Exercise 3 – Employee Management System

**Package:** `company`

This package manages different types of employees using structs, interfaces and maps.

### Employee Interface

The `Employee` interface contains:

- `GetDetails() string`
- `GetSalary() float64`

### Employee Structs

There are two employee types.

**FullTimeEmployee**

- `ID`
- `Name`
- `Position`
- `MonthlySalary`

**PartTimeEmployee**

- `ID`
- `Name`
- `Position`
- `HourlyRate`
- `HoursWorked`

Both employee structs implement the `Employee` interface.

### Company Struct

The `Company` struct stores employees in a `map[uint64]Employee`.

### Main Methods

| Method | Description |
|---|---|
| `NewCompany()` | Creates a new company. |
| `AddEmployee(employee Employee)` | Adds an employee and checks for duplicate IDs. |
| `ListEmployees()` | Prints employee details and salary information. |

The interface allows the company to store different employee types in one map.

### Console Menu

1. Add Full-time Employee
2. Add Part-time Employee
3. List Employees
0. Back

### Sample Session

```text
COMPANY MENU
1.Add Full-time Employee
2.Add Part-time Employee
3.List Employees
0.Back

Choose: 1
Enter ID: 101
Enter name: John
Enter position: Manager
Enter monthly salary: 300000
Employee added successfully.

Choose: 3
ID: 101 | Name: John | Position: Manager | Type: Full-time
Salary: 300000.00
----------------------

Choose: 0
```

## 7. Exercise 4 – Bank Account Simulation

**Package:** `bank`

This package simulates a bank account using structs, methods, pointer receivers and slices.

### BankAccount Struct

The `BankAccount` struct contains:

- `AccountID` – account identifier.
- `Owner` – account owner's name.
- `Balance` – current account balance.
- `Transactions` – a slice containing transaction records.

The `Transaction` struct stores:

- `Type` – transaction type.
- `Amount` – transaction amount.
- `Timestamp` – transaction date and time.

### Main Methods

| Method | Description |
|---|---|
| `NewBankAccount(id, owner)` | Creates a new bank account. |
| `Deposit(amount float64)` | Deposits money if the amount is greater than zero. |
| `Withdraw(amount float64)` | Withdraws money if the amount is valid and does not exceed the balance. |
| `GetBalance()` | Returns the current balance. |
| `ListTransactions()` | Displays the transaction history. |

Every successful deposit or withdrawal is appended to the transaction slice.

Invalid transactions are rejected and are not added to the history.

### Console Menu

1. Create Account
2. Deposit
3. Withdraw
4. Check Balance
5. Transaction History
0. Back

### Sample Session

```text
BANK MENU
1.Create Account
2.Deposit
3.Withdraw
4.Check Balance
5.Transaction History
0.Back

Choose: 1
Enter account ID: 1001
Enter owner name: John
Account created successfully.

Choose: 2
Enter deposit amount: 1000
Deposit successful.

Choose: 4
Current balance: 1000.00

Choose: 3
Enter withdrawal amount: 200
Withdrawal successful.

Choose: 0
```

## 8. Code Formatting and Checking

The following commands can be used to format and check the project.

**Format Go files:**

```bash
gofmt -w .
```

**Check for common programming errors:**

```bash
go vet ./...
```

**Run tests:**

```bash
go test ./...
```

**Run the application:**

```bash
go run .
```

## 9. Git Repository

The project uses Git for version control.

The `.git` directory contains the commit history of the project.

The `.git` directory must be included in the final ZIP archive.
