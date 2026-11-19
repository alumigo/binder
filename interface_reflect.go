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

type InterfaceReflect struct {
	*schema.Interface

	conversions conversion.ConversionsAny
	ComposeValidatorAny
}

func NewInterfaceReflect(n schema.Schema) (Bind, bool, error) {

	asserted, ok := n.(*schema.Interface)
	if !ok {
		return nil, false, nil
	}

	result := &InterfaceReflect{
		Interface: asserted,
	}
	result.Interface.ComposeTraverseSelf.Schema = result

	return result, true, nil
}

func (this *InterfaceReflect) AddConversions(conversions ...conversion.ConversionAny) {

	this.conversions.AddAny(conversions...)
	this.conversions = slices.Clip(arrutil.Filter(this.conversions, func(v conversion.ConversionAny) bool {

		Type := reflect.TypeOf(v.ZeroTargetAny())

		if Type == nil {
			Type = reflect.TypeOf(new(v.ZeroTargetAny()))
		}

		return this.Interface.Implement(Type)
	}))
}

func (this *InterfaceReflect) SetAny(target any, source container.GetAny) (ok bool, err error) {

	value := source.GetAny()
	valueRV := reflect.ValueOf(value)
	valueRT := valueRV.Type()

	ok = this.Interface.Implement(valueRT)
	if !ok {

		var converted any

		converted, ok, err = this.conversions.ConvertAny(value)
		if err != nil {
			return false, err
		}

		valueRV = reflect.ValueOf(converted)
		value = converted
	}

	if !ok {
		return false, errors.NewType(this.Type(), valueRT)
	}

	err = this.ValidateAny(value)
	if err != nil {
		return false, err
	}

	reflect.ValueOf(target).Elem().Set(valueRV)

	return true, nil
}

func (this *InterfaceReflect) IsSettable(value any) (ok bool) {

	return reflect.TypeOf(value) == reflect.PointerTo(this.Interface.Type())

}

func (this *InterfaceReflect) ConcreteNode() schema.Schema {

	return this
}
