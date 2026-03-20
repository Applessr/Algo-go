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

	fmt.Println(results)
}
