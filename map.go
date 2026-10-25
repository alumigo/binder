package binder

import (
	"github.com/alumigo/container"
	"github.com/alumigo/errors"
	"github.com/alumigo/schema"
)

type Map[M ~map[K]V, K comparable, V any] struct {
	*schema.Map
	key  BindType[K]
	item BindType[V]

	ComposeConversion[map[K]V]
	ComposeValidator[map[K]V]
}

func NewMap[M ~map[K]V, K comparable, V any](n schema.Schema) (Bind, bool, error) {

	asserted, ok := n.(*schema.Map)
	if !ok {
		return nil, false, nil
	}

	m := &Map[M, K, V]{
		Map: asserted,
	}

	var err error
	var bind Bind

	{
		bind, ok, err = autoResolve(asserted.Key())
		if !ok || err != nil {
			return nil, ok, err
		}
		m.key, ok = bind.(BindType[K])
		if !ok {
			return nil, false, nil
		}
	}

	{
		bind, ok, err = autoResolve(asserted.Element())
		if !ok || err != nil {
			return nil, ok, err
		}
		m.item, ok = bind.(BindType[V])
		if !ok {
			return nil, false, nil
		}
	}

	return m, true, nil

}

func (this *Map[M, K, V]) Element() schema.Schema {

	return this.item
}

func (this *Map[M, K, V]) Key() schema.Schema {

	return this.key
}

//func (this *Map[M, K, V]) Option(options ...schema.Option) error {
//
//	return schema.Observers(options).Observe(this)
//}
//
//func (this *Map[M, K, V]) OptionRecursive(options ...schema.Option) error {
//
//	err := this.Option(options...)
//	if err != nil {
//		return err
//	}
//
//	err = this.key.OptionRecursive(options...)
//	if err != nil {
//		return err
//	}
//
//	return this.item.OptionRecursive(options...)
//}

func (this *Map[M, K, V]) Traverse(fn schema.Traverser) error {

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

func (this *Map[M, K, V]) SetConverted(target *M, v container.GetAny) (ok bool, err error) {

	var result M

	result, ok, err = this.Conversion.Convert(v.GetAny())
	if err != nil {
		return false, err
	}
	if ok {

		*target = result

		return true, nil
	}

	// fall back to iterator
	return this.SetIterator(target, v)
}

func (this *Map[M, K, V]) SetIterator(target *M, source container.GetAny) (bool, error) {

	sourceKeyValue, ok1 := source.(container.MapGetAny)
	if !ok1 {
		return false, errors.NewTypeFromValue(sourceKeyValue, source)
	}

	closureArg := struct {
		errs   errors.Map
		values M
	}{
		errs: errors.Map{},
	}

	closureArg.values = *target

	if closureArg.values == nil {
		closureArg.values = make(M)
	}

	currentLength := len(closureArg.values)

	sourceKeyValue.IterateAny(func(k any, v any) bool {

		var key K

		ok, err := this.key.SetAny(&key, container.NewValue(k))
		if err != nil {
			closureArg.errs[key] = err
			return true
		}
		if !ok {
			return true
		}

		val, _ := closureArg.values[key]

		var value container.GetAny
		value, ok = v.(container.GetAny)
		if !ok {
			closureArg.errs[k] = errors.NewTypeFromValue(value, v)
			return true
		}

		ok, err = this.item.SetAny(&val, value)
		if err != nil {
			closureArg.errs[key] = err
			return true
		}
		if !ok {
			return true
		}

		closureArg.values[key] = val
		return true
	})

	if len(closureArg.errs) > 0 {

		return false, closureArg.errs
	}

	err := this.Validator.Validate(closureArg.values)
	if err != nil {
		return false, err
	}

	if currentLength != len(closureArg.values) {

		*target = closureArg.values
		return true, nil
	}

	return false, nil
}

func (this *Map[M, K, V]) SetAny(target any, value container.GetAny) (bool, error) {

	return this.Set(target.(*M), value)
}

func (this *Map[M, K, V]) Set(target *M, value container.GetAny) (bool, error) {

	if len(this.Conversion) > 0 {

		return this.SetConverted(target, value)
	}

	return this.SetIterator(target, value)
}

func (this *Map[M, K, V]) ConcreteNode() schema.Schema {

	return this
}

func (this *Map[M, K, V]) IsSettable(value any) bool {

	return PointerTo(this.Type(), value)
}
