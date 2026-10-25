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

func (this *ArrayReflect) AddConversions(conversions []conversion.ConversionAny) {

	this.conversions.AddAny(conversions)
	this.conversions = slices.Clip(conversion.FilterResultFromValue(this.conversions, this.Create(), nil))
}

//func (this *ArrayReflect) Option(options ...schema.Option) error {
//
//	return schema.Observers(options).Observe(this)
//}
//func (this *ArrayReflect) OptionRecursive(options ...schema.Option) error {
//
//	err := this.Option(options...)
//	if err != nil {
//		return err
//	}
//
//	return this.item.OptionRecursive(options...)
//}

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

func (this *ArrayReflect) SetIterator(dest reflect.Value, value container.GetAny) (bool, error) {

	sourceKeyValue, srcOk := value.(container.MapGetAny)
	if !srcOk {
		return false, errors.NewTypeFromValue(sourceKeyValue, value)
	}

	destElement := dest.Elem()
	targetLen := destElement.Len()

	closureArg := struct {
		errs   errors.Map
		isSet  bool
		values []reflect.Value
	}{
		errs: errors.Map{},
	}

	sourceKeyValue.IterateAny(func(k any, v any) bool {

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
		rValues := destElement.Index(i)
		ok, err = this.item.SetAny(rValues.Addr().Interface(), item)
		closureArg.values = append(closureArg.values, rValues)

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

	err := this.ValidateAny(dest.Interface())
	if err != nil {
		return false, err
	}

	if closureArg.isSet {

		// TODO CHeck if can be removed
		dest.Elem().Set(destElement)
	}

	return closureArg.isSet, nil
}

func (this *ArrayReflect) SetConverted(rv reflect.Value, value container.GetAny) (bool, error) {

	result, ok, err := this.conversions.ConvertAny(value.GetAny())
	if err != nil {
		return false, err
	}
	if !ok {
		return this.SetIterator(rv, value)
	}

	err = this.ValidateAny(result)
	if err != nil {
		return false, err
	}

	rv.Elem().Set(reflect.ValueOf(result))
	return true, nil
}

func (this *ArrayReflect) SetAny(target any, value container.GetAny) (bool, error) {

	rv := reflect.ValueOf(target)

	if len(this.conversions) > 0 {

		return this.SetConverted(rv, value)
	}

	return this.SetIterator(rv, value)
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
