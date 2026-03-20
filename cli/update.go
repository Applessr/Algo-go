package cli

import (
	"fmt"

	"github.com/Applessr/student-cli/service"
)

func Update() {

	var name string

	fmt.Print("Search name: ")
	fmt.Scanln(&name)

	results := service.FindStudents(name)

	if len(results) == 0 {
		fmt.Println("Not found")
		return
	}

	fmt.Println(results)
}
