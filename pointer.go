package binder

import (
	"github.com/alumigo/container"
	"github.com/alumigo/schema"
)

type Pointer[T any] struct {
	*schema.Pointer
	item BindType[T]

	ComposeConversion[*T]
	ComposeValidator[*T]
	ComposeIsSettableType[*T]
}

func NewPointer[T any](n schema.Schema) (Bind, bool, error) {

	pointer, ok := n.(*schema.Pointer)
	if !ok {
		return nil, false, nil
	}

	bind, ok1, err := autoResolve(pointer.Element())
	if !ok1 || err != nil {
		return nil, ok1, err
	}

	assert, ok := bind.(BindType[T])
	if !ok {
		return nil, false, nil
	}

	result := &Pointer[T]{
		Pointer: pointer,
		item:    assert,
	}

	return result, true, nil

}

func (this *Pointer[T]) Traverse(fn schema.Traverser) error {

	err := fn(this)
	if err != nil {
		return err
	}

	return this.item.Traverse(fn)

}

func (this *Pointer[T]) extractNonNil(target **T) *T {

	data := *target

	if data == nil {
		return new(T)
	}

	return data
}

func (this *Pointer[T]) setConversion(target **T, value container.GetAny) (bool, error) {

	result, ok, err := this.Conversion.Convert(value.GetAny())
	if !ok || err != nil {
		return ok, err
	}
	//if !ok {
	//
	//	// fall back to iterator
	//	return this.setElement(target, value)
	//}

	*target = result

	return true, nil
}

func (this *Pointer[T]) setElement(target **T, value container.GetAny) (bool, error) {

	data := this.extractNonNil(target)

	ok, err := this.item.Set(data, value)
	if !ok || err != nil {
		return ok, err
	}

	*target = data
	return true, nil

}

func (this *Pointer[T]) Set(target **T, value container.GetAny) (ok bool, err error) {

	if value.GetAny() != nil {

		ok, err = this.setElement(target, value)
		if err != nil {
			return ok, err
		}

		if !ok && len(this.Conversion) > 0 {

			ok, err = this.setConversion(target, value)
			if err != nil {
				return ok, err
			}
		}
	}

	err = this.Validator.Validate(*target)
	if err != nil {
		return false, err
	}

	return ok, err

}

func (this *Pointer[T]) ConcreteNode() schema.Schema {

	return this.item
}

func (this *Pointer[T]) Element() schema.Schema {

	return this.item
}

func (this *Pointer[T]) SetAny(rv any, value container.GetAny) (bool, error) {

	return this.Set(rv.(**T), value)
}
