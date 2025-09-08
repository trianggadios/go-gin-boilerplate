package validator

import (
	"fmt"

	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
)

func registerTranslationEmailCustomValidation(uni *ut.UniversalTranslator, locale string) (string, ut.Translator, func(ut ut.Translator) error, func(ut ut.Translator, fe validator.FieldError) string) {
	switch locale {
	case "id":
		if idTrans, found := uni.GetTranslator("id"); found {
			return "email_custom", idTrans, func(ut ut.Translator) error {
					return ut.Add("email_custom", "{0} harus berupa format yang valid", true)
				}, func(ut ut.Translator, fe validator.FieldError) string {
					t, err := ut.T("email_custom", fe.Field())
					if err != nil {
						fmt.Println("registering email_custom translationFn lang ID error ", err)
					}
					return t
				}
		}
	case "en":
		if enTrans, found := uni.GetTranslator("en"); found {
			return "email_custom", enTrans, func(ut ut.Translator) error {
					return ut.Add("email_custom", "{0} should be in valid format", true)
				}, func(ut ut.Translator, fe validator.FieldError) string {
					t, err := ut.T("email_custom", fe.Field())
					if err != nil {
						fmt.Println("registering email_custom translationFn lang ID error ", err)
					}
					return t
				}
		}
	}
	return "", nil, nil, nil
}
