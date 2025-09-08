package setup

import (
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/locales/en"
	"github.com/go-playground/locales/id"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	enTranslations "github.com/go-playground/validator/v10/translations/en"
	idTranslations "github.com/go-playground/validator/v10/translations/id"
	validatorPkg "github.com/trianggadios/go-gin-boilerplate/pkg/validator"
)

func InitValidator() *ut.UniversalTranslator {
	english := en.New()
	idLang := id.New()
	universalTranslator := ut.New(idLang, idLang, english)

	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		if idTranslator, found := universalTranslator.GetTranslator("id"); found {
			if err := idTranslations.RegisterDefaultTranslations(v, idTranslator); err != nil {
				panic(err)
			}
		}
		if enTranslator, found := universalTranslator.GetTranslator("en"); found {
			if err := enTranslations.RegisterDefaultTranslations(v, enTranslator); err != nil {
				panic(err)
			}
		}

		validatorPkg.RegisterOverrideTagKey(v)
		validatorPkg.RegisterCustomValidations(v)
		validatorPkg.RegisterCustomTranslations(v, universalTranslator)
	}

	return universalTranslator
}
