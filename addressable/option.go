package addressable

import (
	"github.com/alumigo/schema"
	"github.com/alumigo/schema/addressable"
)

type Option interface {
	addressable.Addressable
	Apply(bind schema.Schema) error
}

type OptionStd[T any] struct {
	addressable.Addressable
	options []schema.Traverser
}

func NewOption[T any](field *T, options ...schema.Traverser) *OptionStd[T] {

	result := &OptionStd[T]{
		Addressable: addressable.NewPointer(field),
		options:     options,
	}

	return result
}

func (this *OptionStd[T]) Apply(n schema.Schema) error {

	return schema.Traversers(this.options).Traverse(n)
}
