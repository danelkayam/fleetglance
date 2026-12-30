package common

import (
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
)

var validate *validator.Validate

func init() {
	validate = validator.New(validator.WithRequiredStructEnabled())
	if err := validate.RegisterValidation("notempty", notemptyFieldValidator); err != nil {
		panic(err)
	}
}

func ValidateStruct(s any) error {
	return validate.Struct(s)
}

// ValidateStructExcept skips the named Go fields and their nested values.
func ValidateStructExcept(s any, fields ...string) error {
	return validate.StructExcept(s, fields...)
}

func notemptyFieldValidator(fl validator.FieldLevel) bool {
	field := fl.Field()

	switch field.Kind() {
	case reflect.String:
		return len(strings.TrimSpace(field.String())) > 0

	case reflect.Slice, reflect.Array, reflect.Map:
		return field.Len() > 0
	}

	return false
}
