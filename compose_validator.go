package binder

import "github.com/alumigo/validator"

type ComposeValidator[T any] struct {
	Validator validator.Validators[T]
}

func (this *ComposeValidator[T]) AddValidators(values ...validator.ValidatorAny) {

	this.Validator.AddAny(values...)
}

func (this ComposeValidator[T]) ValidateAny(target any) error {

	return this.Validator.ValidateAny(target)
}

func (this ComposeValidator[T]) Validate(target T) error {

	return this.Validator.Validate(target)
}
