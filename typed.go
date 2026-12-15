package binder

import (
	"github.com/alumigo/container"
	"github.com/alumigo/schema"
)

type Typed[T any] struct {
	BinderAny
}

func NewTyped[T any](options ...schema.Traverser) (Binder[T], bool, error) {

	s, ok, err := AutoFromType[T](options...)
	if !ok || err != nil {
		return nil, ok, err
	}

	result := &Typed[T]{
		BinderAny: s,
	}

	return result, true, nil

}

func (this *Typed[T]) Set(value *T, container container.GetAny) (bool, error) {

	return this.BinderAny.SetAny(value, container)
}

func (this *Typed[T]) Validate(value T) error {

	return this.BinderAny.ValidateAny(value)
}
