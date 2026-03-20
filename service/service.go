package service

import (
	"strings"

	"github.com/Applessr/student-cli/model"
	"github.com/Applessr/student-cli/storage"
)

func AddStudent(student model.Student) {
	students := storage.LoadStudents()
	students = append(students, student)
	storage.SaveStudents(students)
}

func GetStudents() []model.Student {
	return storage.LoadStudents()
}

func DeleteStudent(id int) {
	students := storage.LoadStudents()

	var updated []model.Student

	for _, s := range students {
		if s.ID != id {
			updated = append(updated, s)
		}
	}

	storage.SaveStudents(updated)
}

func UpdateStudent(updated model.Student) {
	students := storage.LoadStudents()

	for i, s := range students {
		if s.ID == updated.ID {
			students[i] = updated
			break
		}
	}

	storage.SaveStudents(students)
}

func FindStudents(keyword string) []model.Student {
	students := storage.LoadStudents()
	var results []model.Student

	for _, s := range students {
		if strings.Contains(strings.ToLower(s.Name), strings.ToLower(keyword)) ||
			strings.Contains(strings.ToLower(s.Lastname), strings.ToLower(keyword)) ||
			strings.Contains(strings.ToLower(s.Gender), strings.ToLower(keyword)) {
			results = append(results, s)
		}
	}

	return results
}

func StudentExists(name, lastname string) bool {
	students := storage.LoadStudents()

	for _, s := range students {
		if s.Name == name && s.Lastname == lastname {
			return true
		}
	}

	return false
}
