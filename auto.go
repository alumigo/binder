package binder

import (
	"reflect"

	"github.com/alumigo/schema"
)

type AutoFactory func(schema.Schema) (BinderAny, bool, error)

func autoResolve(n schema.Schema) (result BinderAny, ok bool, err error) {

	for _, val := range []AutoFactory{
		NewAny,
		NewPrimitive,
		NewStruct,
		NewSlice,
		NewPointer,
		NewInterface,
		NewArray,
		NewMap,
	} {

		result, ok, err = val(n)
		if err != nil {
			return
		}
		if ok {
			return
		}
	}

	return nil, false, err

}

func AutoFromSchema(n schema.Schema, option ...schema.Traverser) (result BinderAny, ok bool, err error) {

	result, ok, err = autoResolve(n)
	if !ok || err != nil {
		return nil, false, err
	}

	err = Options(option...)(result)
	if err != nil {
		return nil, false, err
	}

	return result, true, nil
}

func AutoFromReflection(rt reflect.Type, options ...schema.Traverser) (result BinderAny, ok bool, err error) {

	var n schema.Schema
	n, ok = schema.NewAuto(rt)
	if !ok {
		return nil, false, nil
	}

	return AutoFromSchema(n, options...)

}

func AutoFromType[T any](options ...schema.Traverser) (result BinderAny, ok bool, err error) {

	return AutoFromReflection(reflect.TypeFor[T](), options...)
}
