package validators

import (
	"greenlight/shared/types"
	"net/http"
	"regexp"
	"slices"
	"strings"
)

var (
	EmailRX = regexp.MustCompile("^[a-zA-Z0-9.!#$%&'*+/=?^_`{|}~-]+@[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(?:\\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$")
)

type Validator struct {
	Errors map[string]string
}

func New() *Validator {
	return &Validator{Errors: make(map[string]string)}
}

func (v *Validator) Valid() bool {
	return len(v.Errors) == 0
}

func (v *Validator) AddError(key, message string) {
	if v.Errors == nil {
		v.Errors = make(map[string]string)
	}
	if _, exists := v.Errors[key]; !exists {
		v.Errors[key] = message
	}
}

func (v *Validator) Check(ok bool, key, message string) {
	if !ok {
		v.AddError(key, message)
	}
}

func (v *Validator) CheckEval(eval func() bool, key, message string) {
	if !eval() {
		v.AddError(key, message)
	}
}

func (v *Validator) ValidatorError() error {
	if len(v.Errors) == 0 {
		return nil
	}
	details := []types.ErrorDetails{}
	for key, v := range v.Errors {
		details = append(details, types.ErrorDetails{
			EntityID:  key,
			Message:   v,
			ErrorSlug: strings.Join(strings.Split(strings.ToLower(key), " "), "-"),
		})
	}
	return &types.Error{
		HttpErrorCode: http.StatusBadRequest,
		ErrorSlug:     "request-validation-failed",
		PublicError:   "Request validation failed",
		Details:       details,
	}
}

func PermittedValue[T comparable](value T, permittedValues ...T) bool {
	return slices.Contains(permittedValues, value)
}

func Matches(value string, rx *regexp.Regexp) bool {
	return rx.MatchString(value)
}

func Unique[T comparable](values []T) bool {
	uniqueValues := make(map[T]bool)
	for _, value := range values {
		uniqueValues[value] = true
	}
	return len(values) == len(uniqueValues)
}

func (v *Validator) ValidateEmail(email string) {
	v.Check(email != "", "email", "must be provided")
	v.Check(Matches(email, EmailRX), "email", "must be a valid email address")
}
