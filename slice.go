package binder

import (
	"reflect"
	"slices"

	"github.com/alumigo/container"
	"github.com/alumigo/conversion"
	"github.com/alumigo/errors"
	"github.com/alumigo/schema"
)

type Slice struct {
	*schema.Slice
	item BinderAny

	conversion conversion.ConversionsAny
	ComposeValidatorAny
}

func NewSlice(n schema.Schema) (BinderAny, bool, error) {

	asserted, ok := n.(*schema.Slice)
	if !ok {
		return nil, false, nil
	}

	bind, ok1, err := autoResolve(asserted.Element())
	if !ok1 || err != nil {
		return nil, ok1, err
	}

	result := &Slice{
		Slice: asserted,
		item:  bind,
	}

	return result, true, nil

}

func (this *Slice) AddConversions(conversions ...conversion.ConversionAny) {

	this.conversion.AddAny(conversions...)
	this.conversion = slices.Clip(conversion.FilterResultFromValue(this.conversion, this.Create(), nil))
}

func (this *Slice) ConcreteNode() schema.Schema {

	return this
}

func (this *Slice) Element() schema.Schema {

	return this.item
}

func (this *Slice) Traverse(fn schema.Traverser) error {

	err := fn(this)
	if err != nil {
		return err
	}

	return this.item.Traverse(fn)

}

func (this *Slice) setIterator(dest reflect.Value, source container.MapGetAny) (bool, error) {

	destElement := dest.Elem()
	targetLen := destElement.Len()

	closureArg := struct {
		errs   errors.Map
		isSet  bool
		values []reflect.Value
	}{
		errs: errors.Map{},
	}

	source.IterateAny(func(k any, v any) bool {

		i, ok := k.(int)
		if !ok {

			closureArg.errs[k] = errors.NewTypeFromValue(i, k)
			return true
		}

		var item container.GetAny
		item, ok = v.(container.GetAny)
		if !ok {
			closureArg.errs[k] = errors.NewTypeFromValue(item, v)
			return true
		}

		var err error
		exists := targetLen > i
		if exists {

			rValues := destElement.Index(i)
			ok, err = this.item.SetAny(rValues.Addr().Interface(), item)
			closureArg.values = append(closureArg.values, rValues)

		} else {

			rValue := reflect.New(this.Slice.Element().Type())
			ok, err = this.item.SetAny(rValue.Interface(), item)
			closureArg.values = append(closureArg.values, rValue.Elem())
		}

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

	if closureArg.isSet {

		slice := reflect.MakeSlice(this.Slice.Type(), 0, len(closureArg.values))
		slice = reflect.Append(destElement, closureArg.values...)
		dest.Elem().Set(slice)
	}

	return closureArg.isSet, nil
}

func (this *Slice) setDirect(rv reflect.Value, value container.GetAny) (bool, error) {

	val, err := this.conversion.ConvertAnyOrOriginal(value.GetAny())
	if err != nil {
		return false, err
	}

	if this.Type() == reflect.TypeOf(val) {

		rv.Elem().Set(reflect.ValueOf(val))

		return true, nil
	}

	return false, nil
}

func (this *Slice) SetAny(target any, value container.GetAny) (ok bool, err error) {

	targetRV := reflect.ValueOf(target)
	sourceKeyValue, isKeyValue := value.(container.MapGetAny)
	if isKeyValue {
		ok, err = this.setIterator(targetRV, sourceKeyValue)
		if ok || err != nil {
			return ok, err
		}
	}

	ok, err = this.setDirect(targetRV, value)
	if ok || err != nil {
		return ok, err
	}

	if isKeyValue {
		return
	}
	return false, errors.NewType(targetRV.Type(), reflect.TypeOf(value.GetAny()))

}

func (this *Slice) ValidateAny(target any) error {

	err := this.Validator.ValidateAny(target)
	if err != nil {
		return err
	}

	targetRv := reflect.ValueOf(target)

	l := targetRv.Len()
	errs := make(errors.Map, l)

	for i := range l {

		err = this.item.ValidateAny(targetRv.Index(i).Interface())
		if err != nil {
			errs[i] = err
		}
	}

	if len(errs) > 0 {
		return errs
	}

	return nil
}

func (this *Slice) IsSettable(value any) bool {

	return PointerTo(this.Type(), value)
}
