package httputil

import (
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"sync"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

// errResponseWritten is a sentinel error returned by BindAndValidate after it
// has already written the HTTP error response. Handlers should return nil when
// they receive this error because the response is already committed.
var errResponseWritten = errors.New("response already written")

var (
	validate *validator.Validate
	once     sync.Once
)

func getValidator() *validator.Validate {
	once.Do(func() {
		validate = validator.New(validator.WithRequiredStructEnabled())
		// Use json tag names in error messages instead of Go field names.
		validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
			name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
			if name == "-" {
				return fld.Name
			}
			return name
		})
	})
	return validate
}

// BindAndValidate parses the request body into T, trims all string fields,
// and runs struct validation. Returns a 400 error response on failure.
func BindAndValidate[T any](c *fiber.Ctx) (T, error) {
	var req T
	if err := c.BodyParser(&req); err != nil {
		_ = NoCacheJSON(c, http.StatusBadRequest, ErrorResponse{
			Error: ErrorBody{Code: "VALIDATION_ERROR", Message: "invalid request body"},
		})
		return req, errResponseWritten
	}

	trimStrings(&req)

	if err := getValidator().Struct(req); err != nil {
		_ = NoCacheJSON(c, http.StatusBadRequest, ErrorResponse{
			Error: ErrorBody{Code: "VALIDATION_ERROR", Message: buildValidationMessage(err)},
		})
		return req, errResponseWritten
	}

	return req, nil
}

// trimStrings walks a struct via reflection and TrimSpaces all string and
// *string fields, recursing into struct slices. Fields tagged `notrim:"true"`
// are left unchanged (e.g. passwords where whitespace is intentional).
func trimStrings(v any) {
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Pointer {
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Struct {
		return
	}

	rt := rv.Type()
	for i := range rv.NumField() {
		fv := rv.Field(i)
		if !fv.CanSet() {
			continue
		}
		if rt.Field(i).Tag.Get("notrim") == "true" {
			continue
		}
		switch fv.Kind() {
		case reflect.String:
			fv.SetString(strings.TrimSpace(fv.String()))
		case reflect.Pointer:
			if fv.Type().Elem().Kind() == reflect.String && !fv.IsNil() {
				s := strings.TrimSpace(fv.Elem().String())
				fv.Elem().SetString(s)
			}
		case reflect.Slice:
			for j := range fv.Len() {
				elem := fv.Index(j)
				if elem.Kind() == reflect.Struct {
					trimStrings(elem.Addr().Interface())
				}
			}
		}
	}
}

// buildValidationMessage converts validator.ValidationErrors into a
// user-friendly message listing the offending fields.
func buildValidationMessage(err error) string {
	ve, ok := err.(validator.ValidationErrors)
	if !ok {
		return "validation failed"
	}

	required  := make([]string, 0, len(ve))
	nonBlank  := make([]string, 0, len(ve))
	badEmail  := make([]string, 0, len(ve))
	badURL    := make([]string, 0, len(ve))

	for _, fe := range ve {
		switch fe.Tag() {
		case "required":
			required = append(required, fe.Field())
		case "min":
			nonBlank = append(nonBlank, fe.Field())
		case "email":
			badEmail = append(badEmail, fe.Field())
		case "url":
			badURL = append(badURL, fe.Field())
		default:
			required = append(required, fe.Field())
		}
	}

	var parts []string
	if len(required) > 0 {
		parts = append(parts, fmt.Sprintf("%s %s required",
			strings.Join(required, " and "), pluralVerb(len(required))))
	}
	if len(nonBlank) > 0 {
		parts = append(parts, fmt.Sprintf("%s must not be blank",
			strings.Join(nonBlank, " and ")))
	}
	for _, field := range badEmail {
		parts = append(parts, fmt.Sprintf("%s must be a valid email address", field))
	}
	for _, field := range badURL {
		parts = append(parts, fmt.Sprintf("%s must be a valid URL", field))
	}

	if len(parts) == 0 {
		return "validation failed"
	}
	return strings.Join(parts, "; ")
}

func pluralVerb(n int) string {
	if n == 1 {
		return "is"
	}
	return "are"
}
