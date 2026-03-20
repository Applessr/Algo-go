package cli

import (
	"fmt"

	"github.com/Applessr/student-cli/storage"
)

func ShowAll() {
	students := storage.LoadStudents()

	if len(students) == 0 {
		fmt.Println("No students found")
		return
	}

	for _, s := range students {
		fmt.Printf("Fullname: %s %s | Gender: %s | Phone: %s\n",
			s.Name, s.Lastname, s.Gender, s.Phone)

	}
}
