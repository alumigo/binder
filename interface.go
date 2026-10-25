package binder

import (
	"reflect"

	"github.com/alumigo/container"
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

	return schema.Observers(options).Observe(this)
}

func (this *Interface[T]) OptionRecursive(options ...schema.Traverser) error {

	return this.Option(options...)

}

//func (this *Interface[T]) Traverse(fn func(schema.Schema)) {
//
//	fn(this)
//
//}

func (this *Interface[T]) ConcreteNode() schema.Schema {

	return this
}

func (this *Interface[T]) Set(rv *T, value container.GetAny) (bool, error) {

	result, ok, err := this.Conversion.Convert(value.GetAny())
	if err != nil {
		return false, err
	}

	if ok {
		*rv = result

		err = this.Validator.Validate(result)
		if err != nil {
			return false, err
		}

		return true, nil

	}

	return false, nil
}

func (this *Interface[T]) SetAny(rv any, value container.GetAny) (bool, error) {

	return this.Set(rv.(*T), value)
}
