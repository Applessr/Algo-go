package storage

import (
	"encoding/json"
	"os"

	"github.com/Applessr/student-cli/model"
)

const fileName = "students.json"

func LoadStudents() []model.Student {
	file, err := os.ReadFile(fileName)

	if err != nil {
		return []model.Student{}
	}

	var students []model.Student
	json.Unmarshal(file, &students)

	return students
}

func SaveStudents(students []model.Student) {
	data, _ := json.MarshalIndent(students, "", "  ")
	os.WriteFile(fileName, data, 0644)
}
