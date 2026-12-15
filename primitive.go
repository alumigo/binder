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

type Primitive struct {
	*schema.Primitive

	conversions conversion.ConversionsAny
	ComposeValidatorAny
}

func NewPrimitive(n schema.Schema) (BinderAny, bool, error) {

	asserted, ok := n.(*schema.Primitive)
	if !ok {
		return nil, false, nil
	}

	result := &Primitive{
		Primitive: asserted,
	}
	result.Primitive.ComposeTraverseSelf.Schema = result

	return result, true, nil

}

func (this *Primitive) AddConversions(conversions ...conversion.ConversionAny) {

	this.conversions.AddAny(conversions...)
	this.conversions = slices.Clip(arrutil.Filter(this.conversions, func(v conversion.ConversionAny) bool {

		targetType := reflect.TypeOf(v.ZeroTargetAny())

		if this.Type() == targetType {
			return true
		}

		if this.Type().Kind() == targetType.Kind() {
			return true
		}

		return false

	}))
}

func (this *Primitive) SetAny(target any, container container.GetAny) (bool, error) {

	value, err := this.conversions.ConvertAnyOrOriginal(container.GetAny())
	if err != nil {
		return false, err
	}

	targetRv := reflect.ValueOf(target)

	valueRt := reflect.TypeOf(value)

	if this.Type() == valueRt {

		targetRv.Elem().Set(reflect.ValueOf(value))
		return true, nil
	}

	if valueRt.Kind() == this.Type().Kind() && valueRt.ConvertibleTo(this.Type()) {

		converted := reflect.ValueOf(value).Convert(this.Type())
		targetRv.Elem().Set(converted)
		return true, nil
	}

	return false, errors.NewType(this.Primitive.Type(), reflect.TypeOf(container.GetAny()))
}

func (this *Primitive) IsSettable(value any) (ok bool) {

	if PointerTo(this.Type(), value) {
		return true
	}

	return false

}

func (this *Primitive) ConcreteNode() schema.Schema {

	return this
}
