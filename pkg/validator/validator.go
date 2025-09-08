package validator

import (
	"context"

	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
)

const TranslatorKey = "translator"

func RegisterOverrideTagKey(validator *validator.Validate) {
	validator.RegisterTagNameFunc(overrideTagKey(validator))
}

func RegisterCustomValidations(validator *validator.Validate) {
	validator.RegisterValidation(registerEmailValidation())
}

func RegisterCustomTranslations(validator *validator.Validate, trans *ut.UniversalTranslator) {
	validator.RegisterTranslation(registerTranslationEmailCustomValidation(trans, "id"))
	validator.RegisterTranslation(registerTranslationEmailCustomValidation(trans, "en"))
}

func GetTranslatorFromCtx(c context.Context) ut.Translator {
	tr, ok := c.Value(TranslatorKey).(ut.Translator)
	if !ok {
		return nil
	}
	return tr
}
