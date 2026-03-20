package validation

import "regexp"

func IsValidPhone(phone string) bool {
	re := regexp.MustCompile(`^[0-9]{10}$`)
	return re.MatchString(phone)
}

func ValidateEmergency(contact string, phone string) string {

	if contact != "" && phone == "" {
		return "Emergency phone required"
	}

	if contact == "" && phone != "" {
		return "Emergency contact required"
	}

	if phone != "" && !IsValidPhone(phone) {
		return "Invalid emergency phone"
	}

	return ""
}