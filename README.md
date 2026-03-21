## 📌 Project Description

This project is developed as part of the **Term Project** for the course **CP 398102: Algorithm Analysis and Design**.

The objective of this project is to design and implement a **Student Management System** that stores student information in a file without using any database engine or built-in data management systems. The system is implemented as a command-line interface (CLI) application.

The program allows users to perform basic data management operations, including:

* Adding new student records
* Updating existing student information
* Searching for students by **Name**, **Lastname**, or **Gender**
* Deleting student records

Each student record is represented using a custom-designed data structure and contains the following information:

* Name
* Lastname
* Place of Birth
* Gender
* Telephone Number
* Emergency Contact Person
* Emergency Contact Telephone Number

To comply with the requirements, all data is stored in a file (JSON format), and data manipulation is handled using fundamental data structures and algorithms instead of external database systems. The program demonstrates the use of **slices (dynamic arrays)**, **linear search**, and basic **CRUD operations**, emphasizing algorithmic thinking and data organization.

This project highlights the practical application of algorithm design, data structures, and file-based data persistence in software development.

---
## How to Clone and Run a Go Project from GitHub

### 1. Prerequisites

Make sure you have these installed:
*	**Go**
*	**Git**

Check installation:

```
go version
git --version
```
---

### 2. Clone the Repository

```
git clone https://github.com/Applessr/Algo-go.git
cd Algo-go
```
---

### 3. Install Dependencies
   
```
go mod tidy
```
---

### 4. Run the Project

```
go run main.go
```
---
### 5. Project Structure

```
.
├── cli/
│   ├── add.go
│   ├── find.go
│   ├── menu.go
│   ├── remove.go
│   ├── showAll.go
│   └── update.go
│
├── model/
│   └── student.go
│
├── service/
│   └── service.go
│
├── storage/
│   └── storage.go
│
├── utils/
│   └── capitalize.go
│
├── validation/
│   └── validation.go
│
├── students.json
├── main.go
├── go.mod
├── README.md
```

### 📌 Description
*	**cli/**
Handles all user interactions and commands (e.g., add, remove, update, find).
This layer is responsible for receiving input from the user and calling the appropriate services.

*	**model/**
Defines the core data structures of the application (e.g., Student).
These structs represent how data is organized and used throughout the system.

*	**service/**
Contains the business logic of the application.
It processes data, applies rules, and acts as a bridge between the CLI layer and the storage layer.

*	**storage/**
Responsible for data persistence.
Handles reading from and writing to the JSON file (students.json).

*	**utils/**
Provides reusable helper functions (e.g., string formatting, capitalization).
Helps keep the code clean and avoids duplication.

* **validation/**
Handles input validation and data checking.
Ensures that user input is correct and meets required conditions before processing.

*	**students.json**
Acts as a simple database for storing student records in JSON format.

*	**main.go**
The entry point of the application.
Initializes the program and starts the CLI workflow.
