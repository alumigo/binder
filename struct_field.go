package binder

import (
	"reflect"

	"github.com/alumigo/container"
	"github.com/alumigo/schema"
)

type StructField struct {
	nodeField

	ComposeBind
}

func NewStructField(field schema.Field) (*StructField, bool, error) {

	bind, ok, err := autoResolve(field.Element())
	if !ok || err != nil {
		return nil, ok, err
	}

	result := &StructField{
		nodeField:   field,
		ComposeBind: bind,
	}

	return result, true, nil
}

func (this *StructField) SetReflect(dest reflect.Value, value container.GetAny) (ok bool, err error) {

	ptr := this.nodeField.StructField(dest.Elem()).Addr().Interface()
	return this.ComposeBind.SetAny(ptr, value)
}

func (this *StructField) Traverse(fn schema.Traverser) error {

	return this.ComposeBind.Traverse(fn)

}

func (this *StructField) Element() schema.Schema {

	return this.ComposeBind.(schema.Schema)
}

func (this *StructField) ValidateReflect(dest reflect.Value) (err error) {

	val := this.nodeField.StructField(dest)

	return this.ComposeBind.ValidateAny(val.Interface())

}

func (this *StructField) ValidateAny(dest any) (err error) {

	return this.ValidateReflect(reflect.ValueOf(dest))

}

func (this *StructField) SetAny(dest any, value container.GetAny) (ok bool, err error) {

	return this.SetReflect(reflect.ValueOf(dest), value)

}

func (this *StructField) ConcreteNode() schema.Schema {

	return this
}
