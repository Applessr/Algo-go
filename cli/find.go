package cli

import (
	"fmt"

	"github.com/Applessr/student-cli/service"
)

func Find() {

	var keyword string

	fmt.Print("Search: ")
	fmt.Scanln(&keyword)

	results := service.FindStudents(keyword)

	if len(results) == 0 {
		fmt.Println("No students found")
		return
	}

	for _, s := range results {
		fmt.Printf(
			"Fullname: %s %s | Birthplace: %s | Gender: %s | Phone: %s | Emergency: %s (%s)\n",
			s.Name,
			s.Lastname,
			s.BirthPlace,
			s.Gender,
			s.Phone,
			s.EmergencyContact,
			s.EmergencyPhone,
		)
	}
}
