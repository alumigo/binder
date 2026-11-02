package binder

import (
	"reflect"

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
		return this.setIterateDirect(target, result), nil

	}

	return false, nil
}

func (this *Map[M, K, V]) setIterator(target *M, source container.MapGetAny) (bool, error) {

	closureArg := struct {
		errs   errors.Map
		values M
		isSet  bool
	}{
		errs: errors.Map{},
	}

	closureArg.values = *target

	if closureArg.values == nil {
		closureArg.values = make(M)
	}

	//currentLength := len(closureArg.values)

	source.IterateAny(func(k any, v any) bool {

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
		closureArg.isSet = true
		return true
	})

	if len(closureArg.errs) > 0 {

		return false, closureArg.errs
	}

	if closureArg.isSet {

		*target = closureArg.values
		return true, nil
	}

	return false, nil
}

func (this *Map[M, K, V]) SetAny(target any, value container.GetAny) (bool, error) {

	return this.Set(target.(*M), value)
}

func (this *Map[M, K, V]) setIterateDirect(target *M, value M) bool {

	valueLen := len(value)
	if valueLen == 0 {
		return false
	}

	deref := *target
	if deref == nil {
		*target = value
	}

	for k, v := range value {
		deref[k] = v
	}

	return true

}

func (this *Map[M, K, V]) Set(target *M, value container.GetAny) (ok bool, err error) {

	sourceKeyValue, isKeyValue := value.(container.MapGetAny)
	if isKeyValue {
		ok, err = this.setIterator(target, sourceKeyValue)
		if err != nil {
			return false, err
		}
	}

	if !ok {
		switch asserted := value.GetAny().(type) {
		case M:
			ok = this.setIterateDirect(target, asserted)
		case map[K]V:
			ok = this.setIterateDirect(target, asserted)
		}
	}

	if !ok && len(this.Conversion) > 0 {

		ok, err = this.SetConverted(target, value)
		if err != nil {
			return false, err
		}
	}

	if !ok {
		if !isKeyValue {
			return false, errors.NewType(this.Type(), reflect.TypeOf(value.GetAny()))
		}
	}

	err = this.Validator.Validate(*target)
	if err != nil {
		return false, err
	}

	return ok, nil
}

func (this *Map[M, K, V]) ConcreteNode() schema.Schema {

	return this
}

func (this *Map[M, K, V]) IsSettable(value any) bool {

	return PointerTo(this.Type(), value)
}
