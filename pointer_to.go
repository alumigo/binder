package binder

import "reflect"

func PointerTo(rt reflect.Type, value any) bool {

	Type := reflect.TypeOf(value)

	if Type.Kind() != reflect.Ptr {

		return false
	}

	if Type.Elem() != rt {

		return false
	}

	return true
}
