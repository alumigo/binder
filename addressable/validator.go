package addressable

import (
	"github.com/alumigo/schema/addressable"
	"github.com/alumigo/validator"
)

type Validator interface {
	addressable.Addressable
	Validators() []validator.ValidatorAny
}

type ValidatorStd[T any] struct {
	addressable.Addressable
	Validator validator.Validators[T]
}

func NewValidator[T any](
	field *T,
	validators ...validator.Validator[T],
) *ValidatorStd[T] {

	result := &ValidatorStd[T]{
		Addressable: addressable.NewPointer(field),
		Validator:   validators,
	}

	return result
}

func (v *ValidatorStd[T]) Validators() []validator.ValidatorAny {

	return v.Validator.Validators()
}
