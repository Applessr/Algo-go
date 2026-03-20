package cli

import (
	"fmt"

	"github.com/Applessr/student-cli/service"
)

func Remove() {

	var keyword string

	fmt.Print("Delete name: ")
	fmt.Scanln(&keyword)

	results := service.FindStudents(keyword)

	if len(results) == 0 {
		fmt.Println("Not found")
		return
	}

	service.DeleteStudent(results[0].ID)

	fmt.Println("Deleted")
}
