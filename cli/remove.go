package cli

import (
	"fmt"

	"github.com/Applessr/student-cli/model"
	"github.com/Applessr/student-cli/service"
	"github.com/Applessr/student-cli/utils"
)

func Remove() {
	var name, lastname string

	fmt.Print("Delete Name: ")
	fmt.Scanln(&name)

	if name == "" {
		fmt.Println("Name required")
		return
	}

	name = utils.Capitalize(name)

	fmt.Print("Delete Lastname: ")
	fmt.Scanln(&lastname)

	if lastname == "" {
		fmt.Println("Lastname required")
		return
	}

	lastname = utils.Capitalize(lastname)

	students := service.GetStudents()

	var foundStudent *model.Student

	for i := range students {
		if students[i].Name == name && students[i].Lastname == lastname {
			foundStudent = &students[i]
			break
		}
	}

	if foundStudent == nil {
		fmt.Println("Student not found")
		return
	}

	fmt.Printf(
		"Found: %s %s | Phone: %s\n",
		foundStudent.Name,
		foundStudent.Lastname,
		foundStudent.Phone,
	)

	var confirm string
	fmt.Print("Are you sure to delete? (y/n): ")
	fmt.Scanln(&confirm)

	if confirm != "y" {
		fmt.Println("Cancelled")
		return
	}

	service.DeleteStudent(foundStudent.ID)

	fmt.Println("Deleted successfully")
}
