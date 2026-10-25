package binder

import (
	"reflect"

	"github.com/alumigo/container"
	"github.com/alumigo/errors"
	"github.com/alumigo/schema"
	"github.com/alumigo/types"
)

type Primitive[T types.Primitive] struct {
	*schema.Primitive[T]

	ComposeConversion[T]
	ComposeValidator[T]
	ComposeIsSettableType[T]
}

func NewPrimitive[T types.Primitive](n schema.Schema) (Bind, bool, error) {

	if reflect.TypeFor[T]() != n.Type() {
		return nil, false, nil
	}

	result := &Primitive[T]{
		Primitive: n.(*schema.Primitive[T]),
	}
	result.ComposeTraverseSelf.Schema = result

	return result, true, nil

}

//func (this *Primitive[T]) Option(options ...schema.Option) error {
//
//	return schema.Observers(options).Observe(this)
//}
//
//func (this *Primitive[T]) OptionRecursive(options ...schema.Option) error {
//
//	return this.Option(options...)
//}

func (this *Primitive[T]) Set(rv *T, value container.GetAny) (ok bool, err error) {

	var result T
	raw := value.GetAny()

	if len(this.Conversion) > 0 {

		result, ok, err = this.Conversion.Convert(raw)
		if err != nil {
			return false, err
		}
		if !ok {
			return false, errors.NewTypeFromValue(result, raw)
		}
	}

	if !ok {

		result, ok = raw.(T)

		if !ok {

			return false, errors.NewTypeFromValue(result, raw)
		}
	}

	*rv = result

	err = this.Validator.Validate(result)
	if err != nil {
		return false, err
	}

	return true, nil
}

func (this *Primitive[T]) SetAny(rv any, value container.GetAny) (bool, error) {

	ptrString, ok := rv.(*T)
	if ok {
		return this.Set(ptrString, value)
	}
	return false, nil
}

func (this *Primitive[T]) ConcreteNode() schema.Schema {

	return this
}
