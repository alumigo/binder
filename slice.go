package binder

import (
	"unsafe"

	"github.com/alumigo/container"
	"github.com/alumigo/errors"
	"github.com/alumigo/schema"
)

type Slice[S ~[]E, E any] struct {
	*schema.Slice
	item BindType[E]

	ComposeConversion[[]E]
	ComposeValidator[[]E]
}

func NewSlice[S ~[]E, E any](n schema.Schema) (Bind, bool, error) {

	slice, ok := n.(*schema.Slice)
	if !ok {
		return nil, false, nil
	}

	element, ok1, err := autoResolve(slice.Element())
	if !ok1 || err != nil {
		return nil, ok1, err
	}

	assert, ok2 := element.(BindType[E])
	if !ok2 {
		return nil, false, nil
	}

	result := &Slice[S, E]{
		Slice: slice,
		item:  assert,
	}

	return result, true, nil

}

func (this *Slice[S, E]) Element() schema.Schema {

	return this.item
}

//func (this *Slice[S, E]) Option(options ...schema.Option) error {
//
//	return schema.Observers(options).Observe(this)
//}
//
//func (this *Slice[S, E]) OptionRecursive(options ...schema.Option) error {
//
//	err := this.Option(options...)
//	if err != nil {
//		return err
//	}
//
//	return this.item.OptionRecursive(options...)
//}

func (this *Slice[S, E]) Traverse(fn schema.Traverser) error {

	err := fn(this)
	if err != nil {
		return err
	}

	return this.item.Traverse(fn)

}

func (this *Slice[S, E]) ConcreteNode() schema.Schema {

	return this
}

func (this *Slice[S, E]) IsSettable(value any) bool {

	return PointerTo(this.Type(), value)
}

func (this *Slice[S, E]) SetAny(rv any, value container.GetAny) (bool, error) {

	mainType, ok := rv.(*S)
	if ok {

		ptr := unsafe.Pointer(mainType)
		return this.Set((*[]E)(ptr), value)
	}

	return this.Set(rv.(*[]E), value)

}

func (this *Slice[S, E]) Set(slice *[]E, value container.GetAny) (bool, error) {

	if len(this.Conversion) > 0 {

		return this.SetConverted(slice, value)
	}

	return this.SetIterator(slice, value)
}

func (this *Slice[S, E]) SetIterator(target *[]E, source container.GetAny) (bool, error) {

	sourceKeyValue, srcOk := source.(container.MapGetAny)
	if !srcOk {
		return false, errors.NewTypeFromValue(sourceKeyValue, source)
	}

	closureArg := struct {
		errs   errors.Map
		values []E
		isSet  bool
	}{
		errs:   errors.Map{},
		values: *target,
	}

	currentLength := len(closureArg.values)

	sourceKeyValue.IterateAny(func(k any, v any) bool {

		i, ok := k.(int)
		if !ok {

			closureArg.errs[k] = errors.NewKey(k, errors.NewTypeFromValue(i, k))
			return true
		}

		var item container.GetAny
		item, ok = v.(container.GetAny)
		if !ok {
			closureArg.errs[k] = errors.NewValue(k, errors.NewTypeFromValue(item, v))
			return true
		}

		var val E

		exists := currentLength > i
		if exists {
			val = closureArg.values[i]
		}

		var err error
		ok, err = this.item.Set(&val, item)
		if err != nil {

			closureArg.errs[k] = err

			return true
		}
		if !ok {
			return true
		}

		if exists {
			closureArg.values[i] = val
		} else {
			closureArg.values = append(closureArg.values, val)
		}

		closureArg.isSet = true

		return true
	})

	if len(closureArg.errs) > 0 {

		return false, closureArg.errs
	}

	err := this.Validator.Validate(closureArg.values)
	if err != nil {
		return false, err
	}

	if closureArg.isSet {
		*target = closureArg.values
	}
	return closureArg.isSet, nil

}

func (this *Slice[S, E]) SetConverted(target *[]E, v container.GetAny) (ok bool, err error) {

	var result S

	result, ok, err = this.Conversion.Convert(v.GetAny())
	if err != nil {
		return false, err
	}

	if !ok {

		// fall back to iterator
		return this.SetIterator(target, v)
	}

	err = this.Validator.Validate(result)
	if err != nil {
		return false, err
	}

	*target = result

	return true, nil
}
