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

//func (this *InterfaceReflect) Option(options ...schema.Traverser) error {
//
//	return schema.Observers(options).Observe(this)
//}
//
//func (this *InterfaceReflect) OptionRecursive(options ...schema.Traverser) error {
//
//	return this.Option(options...)
//
//}

//func (this *InterfaceReflect) Traverse(fn schema.Traverser) error {
//
//	fn(this)
//
//}

func (this *InterfaceReflect) AddConversions(conversions []conversion.ConversionAny) {

	this.conversions.AddAny(conversions)
	this.conversions = slices.Clip(arrutil.Filter(this.conversions, func(v conversion.ConversionAny) bool {

		Type := reflect.TypeOf(v.ZeroTargetAny())

		if Type == nil {
			Type = reflect.TypeOf(new(v.ZeroTargetAny()))
		}

		return this.Interface.Implement(Type)
	}))
}

func (this *InterfaceReflect) SetAny(rv any, value container.GetAny) (bool, error) {

	result, ok, err := this.conversions.ConvertAny(value.GetAny())
	if err != nil {
		return false, err
	}

	if !ok {
		result = value.GetAny()

		resultType := reflect.TypeOf(result)
		if !this.Interface.Implement(resultType) {
			return false, errors.NewType(this.Interface.Type(), resultType)
		}
	}

	err = this.ValidateAny(result)
	if err != nil {
		return false, err
	}

	reflect.ValueOf(rv).Elem().Set(reflect.ValueOf(result))

	return true, nil
}

func (this *InterfaceReflect) IsSettable(value any) (ok bool) {

	return reflect.TypeOf(value) == reflect.PointerTo(this.Interface.Type())

}

func (this *InterfaceReflect) ConcreteNode() schema.Schema {

	return this
}
