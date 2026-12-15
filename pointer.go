package binder

import (
	"reflect"
	"slices"

	"github.com/alumigo/container"
	"github.com/alumigo/conversion"
	"github.com/alumigo/schema"
)

type Pointer struct {
	*schema.Pointer
	item BinderAny

	conversions conversion.ConversionsAny
	ComposeValidatorAny
}

func NewPointer(n schema.Schema) (BinderAny, bool, error) {

	asserted, ok := n.(*schema.Pointer)
	if !ok {
		return nil, false, nil
	}

	bind, ok1, err := autoResolve(asserted.Element())
	if !ok1 || err != nil {
		return nil, ok1, err
	}

	result := &Pointer{
		Pointer: asserted,
		item:    bind,
	}

	return result, true, nil

}

func (this *Pointer) Element() schema.Schema {

	return this.item
}

func (this *Pointer) Traverse(fn schema.Traverser) error {

	err := fn(this)
	if err != nil {
		return err
	}

	return this.item.Traverse(fn)

}

func (this *Pointer) AddConversions(conversions ...conversion.ConversionAny) {

	this.conversions.AddAny(conversions...)
	this.conversions = slices.Clip(conversion.FilterResultFromValue(this.conversions, this.Create(), nil))
}

func (this *Pointer) extractNonNil(target reflect.Value) reflect.Value {

	data := target.Elem()

	if data.IsNil() {
		return reflect.New(this.item.Type())
	}

	return data
}

func (this *Pointer) setConverted(target reflect.Value, value container.GetAny) (bool, error) {

	result, ok, err := this.conversions.ConvertAny(value.GetAny())
	if !ok || err != nil {
		return ok, err
	}

	target.Elem().Set(reflect.ValueOf(result))

	return true, nil
}

func (this *Pointer) ConcreteNode() schema.Schema {

	return this.item
}

func (this *Pointer) setItem(targetRv reflect.Value, value container.GetAny) (bool, error) {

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

func (this *Pointer) ValidateAny(target any) (err error) {

	err = this.Validator.ValidateAny(target)
	if err != nil {
		return
	}

	targetRv := reflect.ValueOf(target)
	if !targetRv.IsNil() {
		return this.item.ValidateAny(targetRv.Elem().Interface())
	}

	return nil
}

func (this *Pointer) SetAny(target any, container container.GetAny) (ok bool, err error) {

	targetRV := reflect.ValueOf(target)
	value := container.GetAny()

	if value == nil {
		return
	}

	if len(this.conversions) > 0 {

		ok, err = this.setConverted(targetRV, container)
		if ok || err != nil {
			return
		}
	}

	ok, err = this.setItem(targetRV, container)
	if ok || err != nil {
		return
	}

	return false, nil
}

func (this *Pointer) IsSettable(value any) (ok bool) {

	return reflect.TypeOf(value) == reflect.PointerTo(this.Pointer.Type())
}
