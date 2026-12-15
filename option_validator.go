package binder

import (
	"github.com/alumigo/schema"
	"github.com/alumigo/validator"
)

func OptionValidator(validators ...validator.ValidatorAny) schema.Traverser {

	return schema.NodeOf(func(bind BinderAny) error {

		bind.AddValidators(validators...)

		return nil
	})

}
