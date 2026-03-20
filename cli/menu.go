package cli

import (
	"bufio"
	"fmt"
	"os"
)

var reader = bufio.NewReader(os.Stdin)

func Menu() {

	for {

		fmt.Println("\n1. Add Student")
		fmt.Println("2. Show All Students")
		fmt.Println("3. Find Student")
		fmt.Println("4. Update Student")
		fmt.Println("5. Delete Student")
		fmt.Println("6. Exit")

		fmt.Print("Choose: ")

		var choice int
		fmt.Scanln(&choice)

		switch choice {

		case 1:
			Add()

		case 2:
			ShowAll()

		case 3:
			Find()

		case 4:
			Update()

		case 5:
			Remove()

		case 6:
			fmt.Println("Program are close")
			return

		default:
			fmt.Println("Invalid choice")
		}
	}
}