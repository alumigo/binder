package binder

import (
	"reflect"

	"github.com/alumigo/container"
	"github.com/alumigo/schema"
)

type Struct[T any] struct {
	*StructReflect
}

func NewStruct[T any](
	sc schema.Schema,
) (Bind, bool, error) {

	str, ok, err := NewStructReflect(sc)
	if !ok || err != nil {
		return nil, ok, err
	}

	if reflect.TypeFor[T]() != str.Type() {
		return nil, false, err
	}

	result := &Struct[T]{
		StructReflect: str.(*StructReflect),
	}

	return result, true, nil
}

func (this *Struct[T]) Set(target *T, value container.GetAny) (bool, error) {

	return this.SetReflect(reflect.ValueOf(target), value)

}

func (this *Struct[T]) Traverse(fn schema.Traverser) error {

	err := fn(this)
	if err != nil {
		return err
	}

	return this.TraverseFields(fn)
}
