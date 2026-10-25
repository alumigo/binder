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

func (this *Pointer[T]) extractNonNil(target **T) *T {

	data := *target

	if data == nil {
		return new(T)
	}

	return data
}

//func (this *Pointer[T]) Option(options ...schema.Option) error {
//
//	return schema.Observers(options).Observe(this)
//}
//
//func (this *Pointer[T]) OptionRecursive(options ...schema.Option) error {
//
//	err := this.Option(options...)
//	if err != nil {
//		return err
//	}
//
//	return this.item.OptionRecursive(options...)
//}

func (this *Pointer[T]) Traverse(fn schema.Traverser) error {

	err := fn(this)
	if err != nil {
		return err
	}

	return this.item.Traverse(fn)

}

func (this *Pointer[T]) SetConversion(target **T, value container.GetAny) (bool, error) {

	result, ok, err := this.Conversion.Convert(value.GetAny())
	if err != nil {
		return false, err
	}
	if !ok {

		// fall back to iterator
		return this.SetElement(target, value)
	}

	err = this.Validator.Validate(result)
	if err != nil {
		return false, err
	}

	*target = result

	return true, nil
}

func (this *Pointer[T]) SetElement(target **T, value container.GetAny) (bool, error) {

	data := this.extractNonNil(target)

	ok, err := this.item.Set(data, value)
	if !ok || err != nil {
		return ok, err
	}

	*target = data
	return true, nil

}

func (this *Pointer[T]) Set(target **T, value container.GetAny) (bool, error) {

	if len(this.Conversion) > 0 {

		return this.SetConversion(target, value)
	}

	return this.SetElement(target, value)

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
