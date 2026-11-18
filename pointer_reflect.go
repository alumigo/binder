package binder

import (
	"reflect"
	"slices"

	"github.com/alumigo/container"
	"github.com/alumigo/conversion"
	"github.com/alumigo/schema"
)

type PointerReflect struct {
	*schema.Pointer
	item Bind

	conversions conversion.ConversionsAny
	ComposeValidatorAny
}

func NewPointerReflect(n schema.Schema) (Bind, bool, error) {

	asserted, ok := n.(*schema.Pointer)
	if !ok {
		return nil, false, nil
	}

	bind, ok1, err := autoResolve(asserted.Element())
	if !ok1 || err != nil {
		return nil, ok1, err
	}

	result := &PointerReflect{
		Pointer: asserted,
		item:    bind,
	}

	return result, true, nil

}

func (this *PointerReflect) Element() schema.Schema {

	return this.item
}

func (this *PointerReflect) Traverse(fn schema.Traverser) error {

	err := fn(this)
	if err != nil {
		return err
	}

	return this.item.Traverse(fn)

}

func (this *PointerReflect) AddConversions(conversions []conversion.ConversionAny) {

	this.conversions.AddAny(conversions)
	this.conversions = slices.Clip(conversion.FilterResultFromValue(this.conversions, this.Create(), nil))
}

func (this *PointerReflect) extractNonNil(target reflect.Value) reflect.Value {

	data := target.Elem()

	if data.IsNil() {
		return reflect.New(this.item.Type())
	}

	return data
}

func (this *PointerReflect) setConverted(target reflect.Value, value container.GetAny) (bool, error) {

	result, ok, err := this.conversions.ConvertAny(value.GetAny())
	if !ok || err != nil {
		return ok, err
	}
	//if !ok {
	//	return this.setItem(target, value)
	//}

	target.Elem().Set(reflect.ValueOf(result))

	return true, nil
}

func (this *PointerReflect) ConcreteNode() schema.Schema {

	return this.item
}

func (this *PointerReflect) setItem(targetRv reflect.Value, value container.GetAny) (bool, error) {

	rv := this.extractNonNil(targetRv)

	ok, err := this.item.SetAny(rv.Interface(), value)
	if err != nil {
		return false, err
	}

	if ok {
		targetRv.Elem().Set(rv)
	}

	return ok, nil

}

func (this *PointerReflect) SetAny(target any, value container.GetAny) (ok bool, err error) {

	targetRV := reflect.ValueOf(target)

	if value.GetAny() != nil {

		ok, err = this.setItem(targetRV, value)
		if err != nil {
			return
		}

		if !ok && len(this.conversions) > 0 {

			ok, err = this.setConverted(targetRV, value)
			if err != nil {
				return
			}
		}

	}

	err = this.Validator.ValidateAny(targetRV.Elem().Interface())
	if err != nil {
		return false, err
	}

	return
}

func (this *PointerReflect) IsSettable(value any) (ok bool) {

	return reflect.TypeOf(value) == reflect.PointerTo(this.Pointer.Type())

}
