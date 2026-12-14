package binder

import (
	"reflect"
	"slices"

	"github.com/alumigo/container"
	"github.com/alumigo/conversion"
	"github.com/alumigo/errors"
	"github.com/alumigo/schema"
)

type Array struct {
	*schema.Array
	item Bind

	conversions conversion.ConversionsAny
	ComposeValidatorAny
}

func NewArray(n schema.Schema) (Bind, bool, error) {

	asserted, ok := n.(*schema.Array)
	if !ok {
		return nil, false, nil
	}

	bind, ok1, err := autoResolve(asserted.Element())
	if !ok1 || err != nil {
		return nil, ok1, err
	}

	result := &Array{
		Array: asserted,
		item:  bind,
	}

	return result, true, nil

}

func (this *Array) AddConversions(conversions ...conversion.ConversionAny) {

	this.conversions.AddAny(conversions...)
	this.conversions = slices.Clip(conversion.FilterResultFromValue(this.conversions, this.Create(), nil))
}

func (this *Array) Traverse(fn schema.Traverser) error {

	err := fn(this)
	if err != nil {
		return err
	}
	return this.item.Traverse(fn)

}

func (this *Array) Element() schema.Schema {

	return this.item
}

func (this *Array) ConcreteNode() schema.Schema {

	return this
}

func (this *Array) setIterator(dest reflect.Value, keyValue container.MapGetAny) (bool, error) {

	targetElement := dest.Elem()
	targetLen := targetElement.Len()

	closureArg := struct {
		errs   errors.Map
		isSet  bool
		values []reflect.Value
	}{
		errs: errors.Map{},
	}

	keyValue.IterateAny(func(k any, v any) bool {

		i, ok := k.(int)
		if !ok {
			closureArg.errs[k] = errors.NewTypeFromValue(i, k)
			return true
		}

		if i > targetLen {
			closureArg.errs[k] = errors.NewOutOfRange(targetLen, i)
			return false
		}

		var item container.GetAny
		item, ok = v.(container.GetAny)
		if !ok {
			closureArg.errs[k] = errors.NewTypeFromValue(item, v)
			return true
		}

		var err error
		rvTargetItem := targetElement.Index(i)
		ok, err = this.item.Set(rvTargetItem.Addr().Interface(), item)
		closureArg.values = append(closureArg.values, rvTargetItem)

		if err != nil {
			closureArg.errs[i] = err
			return true
		}
		if !ok {
			return true
		}

		closureArg.isSet = true
		return true
	})

	if len(closureArg.errs) > 0 {

		return false, closureArg.errs
	}

	return closureArg.isSet, nil
}

func (this *Array) setDirect(rv reflect.Value, container container.GetAny) (bool, error) {

	value := container.GetAny()

	if len(this.conversions) > 0 {

		result, ok, err := this.conversions.ConvertAny(value)
		if err != nil {
			return false, err
		}
		if ok {
			value = result
		}
	}

	if this.Type() == reflect.TypeOf(value) {

		rv.Elem().Set(reflect.ValueOf(value))

		return true, nil
	}

	return false, nil
}

func (this *Array) Set(target any, source container.GetAny) (ok bool, err error) {

	rv := reflect.ValueOf(target)

	sourceKeyValue, isKeyValue := source.(container.MapGetAny)
	if isKeyValue {
		ok, err = this.setIterator(rv, sourceKeyValue)
	}

	if !ok {
		ok, err = this.setDirect(rv, source)
		if err != nil {
			return false, err
		}
	}

	if !ok {
		if isKeyValue {
			return false, nil
		}
		return false, errors.NewType(this.Type(), reflect.TypeOf(source.GetAny()))
	}

	return ok, nil
}

func (this *Array) IsSettable(value any) bool {

	return PointerTo(this.Type(), value)
}

func (this *Array) Validate(target any) error {

	if len(this.Validator) == 0 {
		return nil
	}

	return this.Validator.ValidateAny(
		reflect.ValueOf(target).Elem().Interface(),
	)
}
