package validator

import (
	"fmt"
	"reflect"
	"regexp"
	"strings"

	"github.com/go-playground/validator/v10"
)

func overrideTagKey(v *validator.Validate) func(fld reflect.StructField) string {
	return func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	}
}

func registerEmailValidation() (string, func(fl validator.FieldLevel) bool) {
	return "email_custom", func(fl validator.FieldLevel) bool {
		value := fl.Field().String()
		fmt.Println(value)
		valid, _ := regexp.MatchString(`^[\w-\.]+@([\w-]+\.)+[\w-]{2,4}$`, value)
		fmt.Println(valid)
		return valid
	}
}
