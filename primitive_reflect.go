package binder

import (
	"reflect"
	"slices"

	"github.com/alumigo/container"
	"github.com/alumigo/conversion"
	"github.com/alumigo/errors"
	"github.com/alumigo/schema"
	"github.com/gookit/goutil/arrutil"
)

type PrimitiveReflect struct {
	*schema.Primitive

	conversions conversion.ConversionsAny
	ComposeValidatorAny
}

func NewPrimitiveReflect(n schema.Schema) (Bind, bool, error) {

	asserted, ok := n.(*schema.Primitive)
	if !ok {
		return nil, false, nil
	}

	result := &PrimitiveReflect{
		Primitive: asserted,
	}
	result.Primitive.ComposeTraverseSelf.Schema = result

	return result, true, nil

}

func (this *PrimitiveReflect) AddConversions(conversions ...conversion.ConversionAny) {

	this.conversions.AddAny(conversions...)
	this.conversions = slices.Clip(arrutil.Filter(this.conversions, func(v conversion.ConversionAny) bool {

		targetType := reflect.TypeOf(v.ZeroTargetAny())

		if this.Type() == targetType {
			return true
		}

		if targetType.Kind() == targetType.Kind() {
			return true
		}

		return false

	}))
}

func (this *PrimitiveReflect) SetAny(target any, value container.GetAny) (ok bool, err error) {

	reflectValue := reflect.ValueOf(target)

	ok = this.setDirect(reflectValue, value)

	if !ok {
		ok, err = this.setConversion(reflectValue, value)
		if err != nil {
			return false, err
		}
	}

	if !ok {
		return false, errors.NewType(this.Primitive.Type(), reflect.TypeOf(value.GetAny()))
	}

	err = this.ValidateAny(reflectValue.Elem())
	if err != nil {
		return false, err
	}

	return true, nil
}

func (this *PrimitiveReflect) setConversion(target reflect.Value, source container.GetAny) (bool, error) {

	if len(this.conversions) == 0 {

		return false, nil
	}

	value, ok, err := this.conversions.ConvertAny(source.GetAny())
	if !ok || err != nil {
		return ok, err
	}

	return this.setDirectValue(target, value), nil

}

func (this *PrimitiveReflect) setDirect(target reflect.Value, source container.GetAny) bool {

	return this.setDirectValue(target, source.GetAny())

}

func (this *PrimitiveReflect) setDirectValue(target reflect.Value, data any) bool {

	dataReflectType := reflect.TypeOf(data)

	if this.Type() == dataReflectType {

		target.Elem().Set(reflect.ValueOf(data))
		return true
	}

	if dataReflectType.Kind() == this.Type().Kind() && dataReflectType.ConvertibleTo(this.Type()) {

		converted := reflect.ValueOf(data).Convert(this.Type())
		target.Elem().Set(converted)
		return true

	}

	return false

}

func (this *PrimitiveReflect) IsSettable(value any) (ok bool) {

	if PointerTo(this.Type(), value) {
		return true
	}

	return false

}

func (this *PrimitiveReflect) ConcreteNode() schema.Schema {

	return this
}
