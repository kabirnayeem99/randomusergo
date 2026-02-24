package validation

import "regexp"

var nameRe = regexp.MustCompile(`^[A-Za-z][A-Za-z\s'-]{1,49}$`)

func IsValidName(name string) bool {
	return nameRe.MatchString(name)
}

var emailRe = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

func IsValidEmail(email string) bool {
	return emailRe.MatchString(email)
}

var addressRe = regexp.MustCompile(`^[\p{L}0-9\s,.\-\/]{5,120}$`)

func IsValidAddress(addr string) bool {
	return addressRe.MatchString(addr)
}
