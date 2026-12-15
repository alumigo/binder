package validator

import (
	errors3 "errors"
	"fmt"
	"reflect"

	"github.com/alumigo/binder"
	"github.com/alumigo/schema"
	"github.com/alumigo/validator"
)

type Validator[T any] struct {
	binder binder.BinderAny
	validator.ComposeTarget[T]
	validator.ComposeValidatable[T]
	validator.ComposeValidate[T]
}

func NewValidator[T any](
	options []schema.Traverser,
) (*Validator[T], error) {

	b, ok, err := binder.AutoFromReflection(reflect.TypeFor[T](), binder.OptionRecursive(binder.Options(options...)))
	if err != nil {
		return nil, err
	}
	if !ok {
		var t T
		return nil, errors3.New(fmt.Sprintf("cannot create binder for type %s", reflect.TypeOf(t).String()))
	}

	result := &Validator[T]{
		binder: b,
	}

	result.ComposeValidate.ComposeValidator = result
	return result, err

}

func (this *Validator[T]) Validate(data T) error {

	return this.binder.ValidateAny(data)
}

func (this *Validator[T]) Target() any {

	return this.binder.Create()
}

func (this *Validator[T]) Name() string {

	return "Binder"
}
