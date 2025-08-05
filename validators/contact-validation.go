package validators

import (
    "github.com/go-playground/validator/v10"
    "Contact/models"
)

var Validate *validator.Validate = validator.New()

func ValidateContact(contact models.Contact) map[string]string {
    err := Validate.Struct(contact)
    if err == nil {
        return nil
    }

    errors := make(map[string]string)
    for _, e := range err.(validator.ValidationErrors) {
        errors[e.Field()] = e.Tag()
    }
    return errors
}
