package binder

import (
	"reflect"
	"slices"

	"github.com/alumigo/container"
	"github.com/alumigo/conversion"
	"github.com/alumigo/errors"
	"github.com/alumigo/schema"
)

type MapReflect struct {
	*schema.Map
	key  Bind
	item Bind

	conversions conversion.ConversionsAny
	ComposeValidatorAny
}

func NewMapReflect(n schema.Schema) (Bind, bool, error) {

	asserted, ok := n.(*schema.Map)
	if !ok {
		return nil, false, nil
	}

	m := &MapReflect{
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

func (this *MapReflect) AddConversions(conversions []conversion.ConversionAny) {

	this.conversions.AddAny(conversions)
	value := this.Create()
	this.conversions = slices.Clip(conversion.FilterResultFromValue(this.conversions, value, nil))
}

func (this *MapReflect) Element() schema.Schema {

	return this.item
}

func (this *MapReflect) Key() schema.Schema {

	return this.key
}

//func (this *MapReflect) Option(options ...schema.Option) error {
//
//	return schema.Observers(options).Observe(this)
//}
//func (this *MapReflect) OptionRecursive(options ...schema.Option) error {
//
//	err := this.Option(options...)
//	if err != nil {
//		return err
//	}
//
//	err = this.item.OptionRecursive(options...)
//	if err != nil {
//		return err
//	}
//
//	return this.key.OptionRecursive(options...)
//}

func (this *MapReflect) Traverse(fn schema.Traverser) error {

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

func (this *MapReflect) SetIteratorReflect(dest reflect.Value, source container.GetAny) (bool, error) {

	values := dest.Elem()

	if values.IsNil() {
		values = reflect.MakeMap(this.Map.Type())
	}

	sourceKeyValue, ok := source.(container.MapGetAny)
	if !ok {
		return false, errors.NewTypeFromValue(sourceKeyValue, source)
	}

	closureArg := struct {
		errs  errors.Map
		isSet bool
	}{
		errs: errors.Map{},
	}

	sourceKeyValue.IterateAny(func(k any, v any) bool {

		var err error
		key := reflect.New(this.key.Type())

		{
			ok, err = this.key.SetAny(key.Interface(), container.NewValue(k))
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

			ok, err = this.item.SetAny(ptrValue.Interface(), value)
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

	err := this.Validator.ValidateAny(values.Interface())
	if err != nil {
		return false, err
	}

	dest.Elem().Set(values)

	return closureArg.isSet, nil
}

func (this *MapReflect) ConcreteNode() schema.Schema {

	return this
}

func (this *MapReflect) SetConvertedReflect(rv reflect.Value, value container.GetAny) (bool, error) {

	result, ok, err := this.conversions.ConvertAny(value.GetAny())
	if err != nil {
		return false, err
	}
	if !ok {
		return this.SetIteratorReflect(rv, value)
	}

	err = this.Validator.ValidateAny(result)
	if err != nil {
		return false, err
	}

	rv.Elem().Set(reflect.ValueOf(result))
	return true, nil
}

func (this *MapReflect) SetAny(target any, value container.GetAny) (bool, error) {

	rv := reflect.ValueOf(target)

	if len(this.conversions) > 0 {

		return this.SetConvertedReflect(rv, value)
	}

	return this.SetIteratorReflect(rv, value)

}

func (this *MapReflect) IsSettable(value any) bool {

	return PointerTo(this.Type(), value)
}
