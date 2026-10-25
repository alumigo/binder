package binder

import (
	"github.com/alumigo/schema"
	"github.com/alumigo/schema/option"
	"github.com/alumigo/validator"
)

func OptionValidator(validators ...validator.ValidatorAny) schema.Traverser {

	return option.NodeOf(func(bind Bind) error {

		bind.AddValidators(validators)

		return nil
	})

}
