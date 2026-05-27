package userapp

import (
	"net/mail"
	"regexp"
)

var mobilePattern = regexp.MustCompile(`^\+?[1-9]\d{1,14}$`)

func isValidMobile(mobile string) bool {
	return mobilePattern.MatchString(mobile)
}

func isValidEmail(email string) bool {
	_, err := mail.ParseAddress(email)
	return err == nil
}
