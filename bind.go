package binder

import (
	"reflect"

	"github.com/alumigo/container"
	"github.com/alumigo/conversion"
	"github.com/alumigo/schema"
	"github.com/alumigo/validator"
)

type nodeField = schema.Field

type Bind interface {
	schema.Schema
	ComposeBind
}
type StructBind interface {
	schema.StructSchema
	ComposeBind

	FieldsBinder(onlyExported bool) []Field
	FieldBinder(int) Field
}

type BindType[T any] interface {
	Bind
	Set(*T, container.GetAny) (bool, error)
	Validate(T) error
}

type Field interface {
	schema.Field
	ComposeBind

	ValidateReflect(reflect.Value) error
	SetReflect(Struct reflect.Value, value container.GetAny) (bool, error)
}

type Option = schema.Traverser

type ComposeBind interface {
	AddValidators([]validator.ValidatorAny)
	AddConversions([]conversion.ConversionAny)

	ValidateAny(any) error
	SetAny(any, container.GetAny) (bool, error)

	IsSettable(any) bool

	//Option(...schema.Option) error
	//OptionRecursive(...schema.Option) error

	Traverse(schema.Traverser) error
}

type OptionExecutionEvent = func(any) error
