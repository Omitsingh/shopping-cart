package utils

import (
    "regexp"
)

func IsValidEmail(email string) bool {
    emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
    return emailRegex.MatchString(email)
}

func IsValidUsername(username string) bool {
    if len(username) < 3 || len(username) > 50 {
        return false
    }
    usernameRegex := regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
    return usernameRegex.MatchString(username)
}

func IsValidPassword(password string) bool {
    return len(password) >= 6
}