package cli

import (
	"fmt"
	"time"

	"github.com/Applessr/student-cli/model"
	"github.com/Applessr/student-cli/service"
	"github.com/Applessr/student-cli/utils"
	"github.com/Applessr/student-cli/validation"
)

func Add() {

	var name, lastname, birthplace, gender string
	var phone, emergencyContact, emergencyPhone string

	fmt.Print("Name: ")
	fmt.Scanln(&name)

	if name == "" {
		fmt.Println("Name required")
		return
	}

	name = utils.Capitalize(name)

	fmt.Print("Lastname: ")
	fmt.Scanln(&lastname)

	if lastname == "" {
		fmt.Println("Lastname required")
		return
	}

	lastname = utils.Capitalize(lastname)

	if service.StudentExists(name, lastname) {
		fmt.Println("Student already exists")
		return
	}

	fmt.Print("Birthplace: ")
	fmt.Scanln(&birthplace)

	fmt.Print("Gender (Male/Female): ")
	fmt.Scanln(&gender)

	if gender != "Male" && gender != "Female" {
		fmt.Println("Invalid gender")
		return
	}

	fmt.Print("Phone number: ")
	fmt.Scanln(&phone)

	if phone != "" && !validation.IsValidPhone(phone) {
		fmt.Println("Invalid phone number")
		return
	}

	fmt.Print("Emergency contact name: ")
	fmt.Scanln(&emergencyContact)

	fmt.Print("Emergency contact phone: ")
	fmt.Scanln(&emergencyPhone)

	err := validation.ValidateEmergency(emergencyContact, emergencyPhone)

	if err != "" {
		fmt.Println(err)
		return
	}

	student := model.Student{
		ID:               int(time.Now().Unix()),
		Name:             name,
		Lastname:         lastname,
		BirthPlace:       birthplace,
		Gender:           gender,
		Phone:            phone,
		EmergencyContact: emergencyContact,
		EmergencyPhone:   emergencyPhone,
	}

	service.AddStudent(student)

	fmt.Println("Student added successfully")
}
