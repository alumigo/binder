package binder

import (
	"github.com/alumigo/binder/addressable"
	"github.com/alumigo/schema"
	"github.com/alumigo/schema/option"
)

type EmbeddedValidator interface {
	EmbeddedValidator() []addressable.Validator
}

func EmbeddedValidatorExtractor(a any) ([]addressable.Validator, bool) {

	v, ok := a.(EmbeddedValidator)
	if ok {
		return v.EmbeddedValidator(), true
	}

	return nil, false
}

func OptionEmbeddedValidator(n schema.Schema) error {

	return schema.EmbeddedTypeExtractor(EmbeddedValidatorExtractor, func(field schema.Schema, t addressable.Validator) error {

		return option.NodeOf(func(n Bind) error {

			n.AddValidators(t.Validators())
			return nil

		})(field)

	})(n)

}

func OptionEmbeddedValidatorStructField(n schema.Schema) error {

	return schema.EmbeddedStructFieldTypeExtractor(EmbeddedValidatorExtractor, func(field schema.Schema, t addressable.Validator) error {

		return option.NodeOf(func(n Bind) error {

			vs := t.Validators()
			n.AddValidators(vs)
			return nil

		})(field)

	})(n)

}
