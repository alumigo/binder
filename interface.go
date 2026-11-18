package binder

import (
	"reflect"

	"github.com/alumigo/container"
	"github.com/alumigo/errors"
	"github.com/alumigo/schema"
)

type Interface[T any] struct {
	*schema.Interface

	ComposeIsSettableType[T]
	ComposeConversion[T]
	ComposeValidator[T]
}

func NewInterface[T any](n schema.Schema) (Bind, bool, error) {

	asserted, ok := n.(*schema.Interface)
	if !ok {
		return nil, false, nil
	}

	if reflect.TypeFor[T]() != asserted.Type() {
		return nil, false, nil
	}

	result := &Interface[T]{
		Interface: asserted,
	}
	result.Interface.ComposeTraverseSelf.Schema = result

	return result, true, nil
}

func (this *Interface[T]) Option(options ...schema.Traverser) error {

	return schema.Traversers(options).Traverse(this)
}

func (this *Interface[T]) OptionRecursive(options ...schema.Traverser) error {

	return this.Option(options...)

}

func (this *Interface[T]) ConcreteNode() schema.Schema {

	return this
}

func (this *Interface[T]) Set(rv *T, value container.GetAny) (bool, error) {

	rawValue := value.GetAny()
	result, ok := rawValue.(T)

	var err error
	if !ok {
		result, ok, err = this.Conversion.Convert(value.GetAny())
		if err != nil {
			return false, err
		}
	}

	if !ok {
		return false, errors.NewType(this.Type(), reflect.TypeOf(rawValue))
	}

	err = this.Validator.Validate(result)
	if err != nil {
		return false, err
	}

	*rv = result

	return true, nil

}

func (this *Interface[T]) SetAny(rv any, value container.GetAny) (bool, error) {

	return this.Set(rv.(*T), value)
}
