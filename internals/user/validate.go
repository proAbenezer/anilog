package user

import (
	"fmt"
	"regexp"

	platformStrings "github.com/proAbenezer/anilog/internals/platform/strings"
)

func validateUser(u CreateNewUserRquest) error {
	name := platformStrings.TrimString(u.Name)
	username := platformStrings.TrimString(u.Username)
	password := platformStrings.TrimString(u.Password)
	email := platformStrings.TrimString(u.Email)

	// validate Name
	nameRegex := regexp.MustCompile(`^[a-zA-Z ]+$`)
	if !nameRegex.MatchString(name) || len(name) < 2 || len(name) > 100{
		return ErrInvalidName 
	}
	// validate username 

	usernameRegex := regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9]{2,99}$`)
	if !usernameRegex.MatchString(username){
		return ErrInvlaidUsername 
	}

	// validate email 
	emailRegex := regexp.MustCompile(
		`^[a-zA-Z0-9.!#$%&'*+/=?^_ + "" + 
		{|}~-]+@[a-zA-Z0-9-]+(\.[a-zA-Z0-9-]+)*\.[a-zA-Z]{2,}$`,
	)
	if !emailRegex.MatchString(email){
		return ErrInvalidEmail 
	}

	// validate passowrd 
	passwordRegex := regexp.MustCompile(`^\S{8,20}$`)
	lowerRegex := regexp.MustCompile(`[a-z]`)
	upperRegex := regexp.MustCompile(`[A-Z]`)
	numberRegex := regexp.MustCompile(`[0-9]`)
	fmt.Print(password, len(password), passwordRegex.MatchString(password))



	if 
	!passwordRegex.MatchString(password) ||
	!lowerRegex.MatchString(password) || 
	!upperRegex.MatchString(password) || 
	!numberRegex.MatchString(password) {
		return ErrInvalidPassword 
	}

	return nil
}
