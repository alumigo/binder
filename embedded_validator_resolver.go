package binder

import (
	"github.com/alumigo/binder/addressable"
	"github.com/alumigo/schema"
)

type EmbeddedValidator interface {
	EmbeddedValidator(any) ([]addressable.Validator, error)
}

func EmbeddedValidatorExtractor(s any, embeddedParam any) ([]addressable.Validator, bool, error) {

	v, ok := s.(EmbeddedValidator)
	if ok {
		result, err := v.EmbeddedValidator(embeddedParam)
		if err != nil {
			return nil, false, err
		}
		return result, true, nil
	}

	return nil, false, nil
}

func OptionEmbeddedValidator(n schema.Schema) error {

	return OptionEmbeddedValidatorParam(nil)(n)
}

func OptionEmbeddedValidatorParam(param any) schema.Traverser {

	return schema.EmbeddedTypeExtractor(
		func(a any) ([]addressable.Validator, bool, error) {
			return EmbeddedValidatorExtractor(a, param)
		},
		OptionEmbeddedValidatorStructHandler,
	)
}

func OptionEmbeddedValidatorStructField(n schema.Schema) error {

	return OptionEmbeddedValidatorStructFieldParam(nil)(n)
}

func OptionEmbeddedValidatorStructFieldParam(param any) schema.Traverser {

	return schema.EmbeddedStructFieldTypeExtractor(
		func(s any) ([]addressable.Validator, bool, error) {
			return EmbeddedValidatorExtractor(s, param)
		},
		OptionEmbeddedValidatorStructHandler,
	)
}

func OptionEmbeddedValidatorStructHandler(field schema.Schema, t addressable.Validator) error {

	return schema.NodeOf(func(n BinderAny) error {

		n.AddValidators(t.Validators()...)
		return nil

	})(field)

}
