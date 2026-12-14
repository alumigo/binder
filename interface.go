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

type Interface struct {
	*schema.Interface

	conversions conversion.ConversionsAny
	ComposeValidatorAny
}

func NewInterface(n schema.Schema) (Bind, bool, error) {

	asserted, ok := n.(*schema.Interface)
	if !ok {
		return nil, false, nil
	}

	result := &Interface{
		Interface: asserted,
	}
	result.Interface.ComposeTraverseSelf.Schema = result

	return result, true, nil
}

func (this *Interface) AddConversions(conversions ...conversion.ConversionAny) {

	this.conversions.AddAny(conversions...)
	this.conversions = slices.Clip(arrutil.Filter(this.conversions, func(v conversion.ConversionAny) bool {

		Type := reflect.TypeOf(v.ZeroTargetAny())

		if Type == nil {
			Type = reflect.TypeOf(new(v.ZeroTargetAny()))
		}

		return this.Interface.Implement(Type)
	}))
}

func (this *Interface) Set(target any, source container.GetAny) (ok bool, err error) {

	value := source.GetAny()

	if len(this.conversions) > 0 {
		var converted any

		converted, ok, err = this.conversions.ConvertAny(value)
		if err != nil {
			return false, err
		}

		//valueRV = reflect.ValueOf(converted)
		value = converted
	}

	valueRV := reflect.ValueOf(value)
	valueRT := valueRV.Type()

	ok = this.Interface.Implement(valueRT)

	if !ok {
		return false, errors.NewType(this.Type(), valueRT)
	}

	reflect.ValueOf(target).Elem().Set(valueRV)

	return true, nil
}

func (this *Interface) Validate(target any) (err error) {

	return this.ValidateAny(reflect.ValueOf(target).Elem().Interface())

}

func (this *Interface) IsSettable(value any) (ok bool) {

	return reflect.TypeOf(value) == reflect.PointerTo(this.Interface.Type())

}

func (this *Interface) ConcreteNode() schema.Schema {

	return this
}
