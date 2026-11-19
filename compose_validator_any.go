package binder

import (
	"github.com/alumigo/validator"
)

type ComposeValidatorAny struct {
	Validator validator.ValidatorsAny
}

func (this *ComposeValidatorAny) AddValidators(values ...validator.ValidatorAny) {

	this.Validator.AddAny(values...)
}

func (this ComposeValidatorAny) ValidateAny(target any) error {

	return this.Validator.ValidateAny(target)
}
