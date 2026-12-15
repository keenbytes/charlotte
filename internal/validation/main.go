// Package validation wraps github.com/go-playground/validator/v10 with a shared,
// lazily initialised validator instance and project-specific custom rules.
package validation

import (
	"regexp"
	"sync"

	"github.com/go-playground/validator/v10"
)

var (
	once     sync.Once
	validate *validator.Validate

	// identifierRegexp matches names of inputs and outputs.
	identifierRegexp = regexp.MustCompile(`^[0-9a-zA-Z_]{2,50}$`)
)

func get() *validator.Validate {
	once.Do(func() {
		validate = validator.New(validator.WithRequiredStructEnabled())
		_ = validate.RegisterValidation("identifier", func(fl validator.FieldLevel) bool {
			return identifierRegexp.MatchString(fl.Field().String())
		})
	})
	return validate
}

// Struct validates exported fields of s based on their `validate` tags.
// Returned error is of type validator.ValidationErrors when any field fails.
func Struct(s any) error {
	return get().Struct(s)
}
