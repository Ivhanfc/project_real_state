package validators

import (
	"errors"
	"net/mail"
	"regexp"
	"strings"
	"unicode/utf8"
)

// Matches an optional phone number containing 7 to 20 standard phone characters.
var phonePattern = regexp.MustCompile(`^[0-9+\-\s()]{7,20}$`)

// ValidateRegisterInput checks all fields submitted by the registration form.
func ValidateRegisterInput(
	firstName string,
	lastName string,
	phone string,
	email string,
	password string,
	role string,
	licenseNumber string,
	agentType string,
) error {
	firstLen := utf8.RuneCountInString(strings.TrimSpace(firstName))
	if firstLen < 2 || firstLen > 60 {
		return errors.New("el nombre debe tener entre 2 y 60 caracteres")
	}

	lastLen := utf8.RuneCountInString(strings.TrimSpace(lastName))
	if lastLen < 2 || lastLen > 60 {
		return errors.New("el apellido debe tener entre 2 y 60 caracteres")
	}

	trimmedPhone := strings.TrimSpace(phone)
	if trimmedPhone != "" && !phonePattern.MatchString(trimmedPhone) {
		return errors.New("el teléfono no tiene un formato válido")
	}

	if !isValidEmail(email) {
		return errors.New("ingresa un correo electrónico válido")
	}

	passLen := utf8.RuneCountInString(password)
	if passLen < 6 || passLen > 72 {
		return errors.New("la contraseña debe tener entre 6 y 72 caracteres")
	}

	if role != "user" && role != "agent" {
		return errors.New("el rol debe ser 'user' o 'agent'")
	}

	// Extra required fields when registering an agent account.
	if role == "agent" {
		licenseLen := utf8.RuneCountInString(strings.TrimSpace(licenseNumber))
		if licenseLen < 3 || licenseLen > 40 {
			return errors.New("el número de licencia debe tener entre 3 y 40 caracteres")
		}

		agentTypeLen := utf8.RuneCountInString(strings.TrimSpace(agentType))
		if agentTypeLen > 40 {
			return errors.New("el tipo de agente no puede superar 40 caracteres")
		}
	}

	return nil
}

// ValidateLoginInput checks credentials submitted by the login form.
func ValidateLoginInput(email string, password string) error {
	if !isValidEmail(email) {
		return errors.New("ingresa un correo electrónico válido")
	}

	if strings.TrimSpace(password) == "" {
		return errors.New("ingresa tu contraseña")
	}

	return nil
}

// ValidateContactMessage checks the length of a buyer visit/contact request message.
func ValidateContactMessage(message string) error {
	msgLen := utf8.RuneCountInString(strings.TrimSpace(message))
	if msgLen < 10 {
		return errors.New("el mensaje debe tener al menos 10 caracteres")
	}
	if msgLen > 500 {
		return errors.New("el mensaje no puede superar los 500 caracteres")
	}
	return nil
}

// isValidEmail verifies basic email address syntax with a domain part.
func isValidEmail(email string) bool {
	trimmed := strings.TrimSpace(email)
	if trimmed == "" || !strings.Contains(trimmed, ".") {
		return false
	}
	parsed, err := mail.ParseAddress(trimmed)
	return err == nil && parsed.Address == trimmed
}
