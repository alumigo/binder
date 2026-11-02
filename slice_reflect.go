package binder

import (
	"reflect"
	"slices"

	"github.com/alumigo/container"
	"github.com/alumigo/conversion"
	"github.com/alumigo/errors"
	"github.com/alumigo/schema"
)

type SliceReflect struct {
	*schema.Slice
	item Bind

	conversion conversion.ConversionsAny
	ComposeValidatorAny
}

func NewSliceReflect(n schema.Schema) (Bind, bool, error) {

	asserted, ok := n.(*schema.Slice)
	if !ok {
		return nil, false, nil
	}

	bind, ok1, err := autoResolve(asserted.Element())
	if !ok1 || err != nil {
		return nil, ok1, err
	}

	result := &SliceReflect{
		Slice: asserted,
		item:  bind,
	}

	return result, true, nil

}

func (this *SliceReflect) AddConversions(conversions []conversion.ConversionAny) {

	this.conversion.AddAny(conversions)
	this.conversion = slices.Clip(conversion.FilterResultFromValue(this.conversion, this.Create(), nil))
}

//func (this *SliceReflect) Option(options ...schema.Option) error {
//
//	return schema.Observers(options).Observe(this)
//}

func (this *SliceReflect) ConcreteNode() schema.Schema {

	return this
}

func (this *SliceReflect) Element() schema.Schema {

	return this.item
}

func (this *SliceReflect) Traverse(fn schema.Traverser) error {

	err := fn(this)
	if err != nil {
		return err
	}

	return this.item.Traverse(fn)

}

func (this *SliceReflect) setIterator(dest reflect.Value, source container.MapGetAny) (bool, error) {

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

func (this *SliceReflect) setConverted(rv reflect.Value, value container.GetAny) (bool, error) {

	result, ok, err := this.conversion.ConvertAny(value.GetAny())
	if !ok || err != nil {
		return ok, err
	}

	rv.Elem().Set(reflect.ValueOf(result))
	return true, nil
}

func (this *SliceReflect) setDirect(rv reflect.Value, value container.GetAny) bool {

	raw := value.GetAny()

	if this.Type() == reflect.TypeOf(raw) {

		rv.Elem().Set(reflect.ValueOf(raw))
		return true
	}

	return false
}

func (this *SliceReflect) SetAny(target any, value container.GetAny) (ok bool, err error) {

	targetRV := reflect.ValueOf(target)
	sourceKeyValue, isKeyValue := value.(container.MapGetAny)
	if isKeyValue {
		ok, err = this.setIterator(targetRV, sourceKeyValue)
		if err != nil {
			return false, err
		}
	}

	if !ok {
		ok = this.setDirect(targetRV, value)
	}

	if !ok && len(this.conversion) > 0 {

		ok, err = this.setConverted(targetRV, value)
		if err != nil {
			return false, err
		}
	}

	if !ok {
		if !isKeyValue {
			return false, errors.NewType(targetRV.Type(), reflect.TypeOf(value.GetAny()))
		}
	}

	err = this.Validator.ValidateAny(targetRV.Elem().Interface())
	if err != nil {
		return false, err
	}

	return ok, nil

}

func (this *SliceReflect) IsSettable(value any) bool {

	return PointerTo(this.Type(), value)
}
