package binder

import (
	"reflect"
	"slices"

	"github.com/alumigo/container"
	"github.com/alumigo/conversion"
	"github.com/alumigo/errors"
	"github.com/alumigo/schema"
)

type Map struct {
	*schema.Map
	key  Bind
	item Bind

	conversions conversion.ConversionsAny
	ComposeValidatorAny
}

func NewMap(n schema.Schema) (Bind, bool, error) {

	asserted, ok := n.(*schema.Map)
	if !ok {
		return nil, false, nil
	}

	m := &Map{
		Map: asserted,
	}

	var err error

	m.item, ok, err = autoResolve(asserted.Element())
	if !ok || err != nil {
		return nil, ok, err
	}

	m.key, ok, err = autoResolve(asserted.Key())
	if !ok || err != nil {
		return nil, ok, err
	}

	return m, true, nil

}

func (this *Map) AddConversions(conversions ...conversion.ConversionAny) {

	this.conversions.AddAny(conversions...)
	value := this.Create()
	this.conversions = slices.Clip(conversion.FilterResultFromValue(this.conversions, value, nil))
}

func (this *Map) Element() schema.Schema {

	return this.item
}

func (this *Map) Key() schema.Schema {

	return this.key
}

func (this *Map) Traverse(fn schema.Traverser) error {

	err := fn(this)
	if err != nil {
		return err
	}

	err = this.key.Traverse(fn)
	if err != nil {
		return err
	}

	return this.item.Traverse(fn)

}

func (this *Map) setIteratorReflect(dest reflect.Value, sourceKeyValue container.MapGetAny) (bool, error) {

	values := dest.Elem()

	if values.IsNil() {
		values = reflect.MakeMap(this.Map.Type())
	}

	closureArg := struct {
		errs  errors.Map
		isSet bool
	}{
		errs: errors.Map{},
	}

	sourceKeyValue.IterateAny(func(k any, v any) bool {

		var ok bool
		var err error
		key := reflect.New(this.key.Type())

		{
			ok, err = this.key.Set(key.Interface(), container.NewValue(k))
			if err != nil {
				closureArg.errs[key] = err
				return true
			}
			if !ok {
				return true
			}
		}

		ptrValue := reflect.New(this.item.Type())
		val := values.MapIndex(key.Elem())
		if val.IsValid() {
			ptrValue.Elem().Set(val)
		}

		{
			var value container.GetAny
			value, ok = v.(container.GetAny)
			if !ok {
				closureArg.errs[k] = errors.NewTypeFromValue(value, v)
				return true
			}

			ok, err = this.item.Set(ptrValue.Interface(), value)
			if err != nil {

				closureArg.errs[key] = err
				return true
			}
			if !ok {
				return true
			}
		}

		closureArg.isSet = true
		values.SetMapIndex(key.Elem(), ptrValue.Elem())
		return true
	})

	if len(closureArg.errs) > 0 {
		return false, closureArg.errs
	}

	dest.Elem().Set(values)

	return closureArg.isSet, nil
}

func (this *Map) ConcreteNode() schema.Schema {

	return this
}

func (this *Map) setDirect(rv reflect.Value, container container.GetAny) (ok bool, err error) {

	raw := container.GetAny()

	if len(this.conversions) > 0 {

		var converted any
		converted, ok, err = this.conversions.ConvertAny(raw)
		if err != nil {
			return ok, err
		}
		if ok {
			raw = converted
		}
	}

	if this.Type() == reflect.TypeOf(raw) {

		rv.Elem().Set(reflect.ValueOf(raw))
		return true, nil
	}

	return false, nil
}

func (this *Map) Validate(target any) (err error) {

	return this.Validator.ValidateAny(reflect.ValueOf(target).Elem().Interface())
}

func (this *Map) Set(target any, value container.GetAny) (ok bool, err error) {

	targetRV := reflect.ValueOf(target)
	sourceKeyValue, isKeyValue := value.(container.MapGetAny)
	if isKeyValue {
		ok, err = this.setIteratorReflect(targetRV, sourceKeyValue)
		if ok || err != nil {
			return ok, err
		}
	}

	ok, err = this.setDirect(targetRV, value)
	if ok || err != nil {
		return ok, err
	}

	if isKeyValue {
		return false, nil
	}
	return false, errors.NewType(targetRV.Type(), reflect.TypeOf(value.GetAny()))

}

func (this *Map) IsSettable(value any) bool {

	return PointerTo(this.Type(), value)
}
