package cli

import (
	"fmt"

	"github.com/Applessr/student-cli/service"
	"github.com/Applessr/student-cli/storage"
	"github.com/Applessr/student-cli/utils"
	"github.com/Applessr/student-cli/validation"
)

func Update() {
	var name, lastname string

	fmt.Print("Search name: ")
	fmt.Scanln(&name)

	if name == "" {
		fmt.Println("Name required")
		return
	}

	name = utils.Capitalize(name)

	fmt.Print("Search lastname: ")
	fmt.Scanln(&lastname)

	if lastname == "" {
		fmt.Println("Lastname required")
		return
	}

	lastname = utils.Capitalize(lastname)

	students := storage.LoadStudents()

	var studentIndex = -1

	for i, s := range students {
		if s.Name == name && s.Lastname == lastname {
			studentIndex = i
			break
		}
	}

	if studentIndex == -1 {
		fmt.Println("Student not found")
		return
	}

	student := students[studentIndex]
	for {
		fmt.Println("\n--- Update Menu ---")
		fmt.Println("1. Name")
		fmt.Println("2. Lastname")
		fmt.Println("3. Birthplace")
		fmt.Println("4. Phone")
		fmt.Println("5. Emergency Contact")
		fmt.Println("6. Emergency Phone")
		fmt.Println("7. Exit")

		var choice int
		fmt.Print("Choose: ")
		fmt.Scanln(&choice)

		switch choice {
		case 1:
			var newName string
			fmt.Print("New Name: ")
			fmt.Scanln(&newName)
			if newName != "" {
				student.Name = newName
			}

		case 2:
			var newLastname string
			fmt.Print("New Lastname: ")
			fmt.Scanln(&newLastname)
			if newLastname != "" {
				student.Lastname = newLastname
			}

		case 3:
			var newBirth string
			fmt.Print("New Birthplace: ")
			fmt.Scanln(&newBirth)
			if newBirth != "" {
				student.BirthPlace = newBirth
			}

		case 4:
			var newPhone string
			fmt.Print("New Phone: ")
			fmt.Scanln(&newPhone)
			if newPhone != "" && !validation.IsValidPhone(newPhone) {
				fmt.Println("Invalid phone number")
				return
			}
			if newPhone != "" {
				student.Phone = newPhone
			}

		case 5:
			var newContact string
			fmt.Print("New Emergency Contact: ")
			fmt.Scanln(&newContact)

			if newContact != "" {
				var newPhone string
				fmt.Print("Enter Emergency Phone: ")
				fmt.Scanln(&newPhone)

				if newPhone == "" {
					fmt.Println("Emergency phone required")
					continue
				}
				if !validation.IsValidPhone(newPhone) {
					fmt.Println("Invalid phone number")
					continue
				}

				student.EmergencyContact = newContact
				student.EmergencyPhone = newPhone
			}

		case 6:
			var newEmergencyPhone string
			fmt.Print("New Emergency Phone: ")
			fmt.Scanln(&newEmergencyPhone)

			if newEmergencyPhone != "" {
				if !validation.IsValidPhone(newEmergencyPhone) {
					fmt.Println("Invalid phone number")
					continue
				}

				student.EmergencyPhone = newEmergencyPhone
			}

		case 7:
			err := validation.ValidateEmergency(
				student.EmergencyContact,
				student.EmergencyPhone,
			)

			if err != "" {
				fmt.Println(err)
				continue
			}

			service.UpdateStudent(student)
			fmt.Println("Updated successfully")
			return

		default:
			fmt.Println("Invalid choice")
		}
	}
}
