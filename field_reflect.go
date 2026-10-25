package binder

import (
	"reflect"

	"github.com/alumigo/container"
	"github.com/alumigo/schema"
)

type FieldReflect struct {
	nodeField

	ComposeBind
	//schema.ComposeTraverseSelf
}

func NewFieldReflect(field schema.Field) (*FieldReflect, bool, error) {

	bind, ok, err := autoResolve(field.Element())
	if !ok || err != nil {
		return nil, ok, err
	}

	result := &FieldReflect{
		nodeField:   field,
		ComposeBind: bind,
	}
	//result.ComposeTraverseSelf.Schema = result

	return result, true, nil
}

func (this *FieldReflect) SetReflect(dest reflect.Value, value container.GetAny) (ok bool, err error) {

	ptr := this.nodeField.StructField(dest.Elem()).Addr().Interface()
	return this.ComposeBind.SetAny(ptr, value)
}

//func (this *FieldReflect) Option(options ...schema.Option) error {
//
//	return this.ComposeBind.Option(options...)
//}
//
//func (this *FieldReflect) OptionRecursive(options ...schema.Option) error {
//
//	return this.ComposeBind.OptionRecursive(options...)
//}

func (this *FieldReflect) Traverse(fn schema.Traverser) error {

	return this.ComposeBind.Traverse(fn)

}

func (this *FieldReflect) Element() schema.Schema {

	return this.ComposeBind.(schema.Schema)
}

func (this *FieldReflect) ValidateReflect(dest reflect.Value) (err error) {

	val := this.nodeField.StructField(dest.Elem()).Interface()

	return this.ComposeBind.ValidateAny(val)

}

func (this *FieldReflect) SetAny(dest any, value container.GetAny) (ok bool, err error) {

	return this.SetReflect(reflect.ValueOf(dest), value)

}

func (this *FieldReflect) ConcreteNode() schema.Schema {

	return this
}
