package binder

import (
	"reflect"
	"slices"

	"github.com/alumigo/container"
	"github.com/alumigo/conversion"
	"github.com/alumigo/errors"
	"github.com/alumigo/schema"
)

type ArrayReflect struct {
	*schema.Array
	item Bind

	conversions conversion.ConversionsAny
	ComposeValidatorAny
}

func NewArrayReflect(n schema.Schema) (Bind, bool, error) {

	asserted, ok := n.(*schema.Array)
	if !ok {
		return nil, false, nil
	}

	bind, ok1, err := autoResolve(asserted.Element())
	if !ok1 || err != nil {
		return nil, ok1, err
	}

	result := &ArrayReflect{
		Array: asserted,
		item:  bind,
	}

	return result, true, nil

}

func (this *ArrayReflect) AddConversions(conversions ...conversion.ConversionAny) {

	this.conversions.AddAny(conversions...)
	this.conversions = slices.Clip(conversion.FilterResultFromValue(this.conversions, this.Create(), nil))
}

func (this *ArrayReflect) Traverse(fn schema.Traverser) error {

	err := fn(this)
	if err != nil {
		return err
	}
	return this.item.Traverse(fn)

}

func (this *ArrayReflect) Element() schema.Schema {

	return this.item
}

func (this *ArrayReflect) ConcreteNode() schema.Schema {

	return this
}

func (this *ArrayReflect) setIterator(dest reflect.Value, keyValue container.MapGetAny) (bool, error) {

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
		ok, err = this.item.SetAny(rvTargetItem.Addr().Interface(), item)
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

func (this *ArrayReflect) setConverted(rv reflect.Value, value container.GetAny) (bool, error) {

	result, ok, err := this.conversions.ConvertAny(value.GetAny())
	if !ok || err != nil {
		return ok, err
	}

	return this.setDirect(rv, container.NewValue(result)), nil

}

func (this *ArrayReflect) setDirect(rv reflect.Value, value container.GetAny) bool {

	directValue := value.GetAny()

	if this.Type() == reflect.TypeOf(directValue) {

		rv.Elem().Set(reflect.ValueOf(directValue))

		return true
	}

	return false
}

func (this *ArrayReflect) SetAny(target any, source container.GetAny) (ok bool, err error) {

	rv := reflect.ValueOf(target)

	sourceKeyValue, isKeyValue := source.(container.MapGetAny)
	if isKeyValue {
		ok, err = this.setIterator(rv, sourceKeyValue)
	}

	if !ok {
		ok = this.setDirect(rv, source)
	}

	if !ok && len(this.conversions) > 0 {

		ok, err = this.setConverted(rv, source)
		if err != nil {
			return ok, err
		}
	}

	if !ok {
		if isKeyValue {
			return false, nil
		}
		return false, errors.NewType(this.Type(), reflect.TypeOf(source.GetAny()))
	}

	err = this.ValidateAny(target)
	if err != nil {
		return false, err
	}
	return ok, nil
}

func (this *ArrayReflect) IsSettable(value any) bool {

	return PointerTo(this.Type(), value)
}

func (this *ArrayReflect) ValidateAny(target any) error {

	if len(this.Validator) == 0 {
		return nil
	}

	rv := reflect.ValueOf(target)
	return this.Validator.ValidateAny(rv.Elem().Interface())
}
