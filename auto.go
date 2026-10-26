package binder

import (
	"reflect"

	"github.com/alumigo/schema"
	"github.com/zolstein/sync-map"
)

var factories []AutoFactory

// var factoriesMapped map[reflect.Type]AutoFactory
var factoriesMapped *sync_map.Map[reflect.Type, AutoFactory]

type AutoFactory func(schema.Schema) (Bind, bool, error)

func init() {

	factories = []AutoFactory{
		NewAny,
		NewPrimitiveReflect,
		NewStructReflect,
		NewSliceReflect,
		NewPointerReflect,
		NewInterfaceReflect,
		NewArrayReflect,
		NewMapReflect,
	}

	factoriesMapped = &sync_map.Map[reflect.Type, AutoFactory]{}
	// primitive
	factoriesMapped.Store(reflect.TypeFor[bool](), NewPrimitive[bool])
	factoriesMapped.Store(reflect.TypeFor[int](), NewPrimitive[int])
	factoriesMapped.Store(reflect.TypeFor[int8](), NewPrimitive[int8])
	factoriesMapped.Store(reflect.TypeFor[int16](), NewPrimitive[int16])
	factoriesMapped.Store(reflect.TypeFor[int32](), NewPrimitive[int32])
	factoriesMapped.Store(reflect.TypeFor[int64](), NewPrimitive[int64])
	factoriesMapped.Store(reflect.TypeFor[uint](), NewPrimitive[uint])
	factoriesMapped.Store(reflect.TypeFor[uint8](), NewPrimitive[uint8])
	factoriesMapped.Store(reflect.TypeFor[uint16](), NewPrimitive[uint16])
	factoriesMapped.Store(reflect.TypeFor[uint32](), NewPrimitive[uint32])
	factoriesMapped.Store(reflect.TypeFor[uint64](), NewPrimitive[uint64])
	factoriesMapped.Store(reflect.TypeFor[float32](), NewPrimitive[float32])
	factoriesMapped.Store(reflect.TypeFor[float64](), NewPrimitive[float64])
	factoriesMapped.Store(reflect.TypeFor[string](), NewPrimitive[string])

	// pointer
	factoriesMapped.Store(reflect.TypeFor[*bool](), NewPointer[bool])
	factoriesMapped.Store(reflect.TypeFor[*int](), NewPointer[int])
	factoriesMapped.Store(reflect.TypeFor[*int8](), NewPointer[int8])
	factoriesMapped.Store(reflect.TypeFor[*int16](), NewPointer[int16])
	factoriesMapped.Store(reflect.TypeFor[*int32](), NewPointer[int32])
	factoriesMapped.Store(reflect.TypeFor[*int64](), NewPointer[int64])
	factoriesMapped.Store(reflect.TypeFor[*uint](), NewPointer[uint])
	factoriesMapped.Store(reflect.TypeFor[*uint8](), NewPointer[uint8])
	factoriesMapped.Store(reflect.TypeFor[*uint16](), NewPointer[uint16])
	factoriesMapped.Store(reflect.TypeFor[*uint32](), NewPointer[uint32])
	factoriesMapped.Store(reflect.TypeFor[*uint64](), NewPointer[uint64])
	factoriesMapped.Store(reflect.TypeFor[*float32](), NewPointer[float32])
	factoriesMapped.Store(reflect.TypeFor[*float64](), NewPointer[float64])
	factoriesMapped.Store(reflect.TypeFor[*string](), NewPointer[string])

	// slice
	factoriesMapped.Store(reflect.TypeFor[[]bool](), NewSlice[[]bool])
	factoriesMapped.Store(reflect.TypeFor[[]int](), NewSlice[[]int])
	factoriesMapped.Store(reflect.TypeFor[[]int8](), NewSlice[[]int8])
	factoriesMapped.Store(reflect.TypeFor[[]int16](), NewSlice[[]int16])
	factoriesMapped.Store(reflect.TypeFor[[]int32](), NewSlice[[]int32])
	factoriesMapped.Store(reflect.TypeFor[[]int64](), NewSlice[[]int64])
	factoriesMapped.Store(reflect.TypeFor[[]uint](), NewSlice[[]uint])
	factoriesMapped.Store(reflect.TypeFor[[]uint8](), NewSlice[[]uint8])
	factoriesMapped.Store(reflect.TypeFor[[]uint16](), NewSlice[[]uint16])
	factoriesMapped.Store(reflect.TypeFor[[]uint32](), NewSlice[[]uint32])
	factoriesMapped.Store(reflect.TypeFor[[]uint64](), NewSlice[[]uint64])
	factoriesMapped.Store(reflect.TypeFor[[]float32](), NewSlice[[]float32])
	factoriesMapped.Store(reflect.TypeFor[[]float64](), NewSlice[[]float64])
	factoriesMapped.Store(reflect.TypeFor[[]string](), NewSlice[[]string])

	// map[bool]x
	factoriesMapped.Store(reflect.TypeFor[map[bool]bool](), NewMap[map[bool]bool])
	factoriesMapped.Store(reflect.TypeFor[map[bool]int](), NewMap[map[bool]int])
	factoriesMapped.Store(reflect.TypeFor[map[bool]int8](), NewMap[map[bool]int8])
	factoriesMapped.Store(reflect.TypeFor[map[bool]int16](), NewMap[map[bool]int16])
	factoriesMapped.Store(reflect.TypeFor[map[bool]int32](), NewMap[map[bool]int32])
	factoriesMapped.Store(reflect.TypeFor[map[bool]int64](), NewMap[map[bool]int64])
	factoriesMapped.Store(reflect.TypeFor[map[bool]uint](), NewMap[map[bool]uint])
	factoriesMapped.Store(reflect.TypeFor[map[bool]uint8](), NewMap[map[bool]uint8])
	factoriesMapped.Store(reflect.TypeFor[map[bool]uint16](), NewMap[map[bool]uint16])
	factoriesMapped.Store(reflect.TypeFor[map[bool]uint32](), NewMap[map[bool]uint32])
	factoriesMapped.Store(reflect.TypeFor[map[bool]uint64](), NewMap[map[bool]uint64])
	factoriesMapped.Store(reflect.TypeFor[map[bool]float32](), NewMap[map[bool]float32])
	factoriesMapped.Store(reflect.TypeFor[map[bool]float64](), NewMap[map[bool]float64])
	factoriesMapped.Store(reflect.TypeFor[map[bool]string](), NewMap[map[bool]string])

	//// map[int]x
	factoriesMapped.Store(reflect.TypeFor[map[int]bool](), NewMap[map[int]bool])
	factoriesMapped.Store(reflect.TypeFor[map[int]int](), NewMap[map[int]int])
	factoriesMapped.Store(reflect.TypeFor[map[int]int8](), NewMap[map[int]int8])
	factoriesMapped.Store(reflect.TypeFor[map[int]int16](), NewMap[map[int]int16])
	factoriesMapped.Store(reflect.TypeFor[map[int]int32](), NewMap[map[int]int32])
	factoriesMapped.Store(reflect.TypeFor[map[int]int64](), NewMap[map[int]int64])
	factoriesMapped.Store(reflect.TypeFor[map[int]uint](), NewMap[map[int]uint])
	factoriesMapped.Store(reflect.TypeFor[map[int]uint8](), NewMap[map[int]uint8])
	factoriesMapped.Store(reflect.TypeFor[map[int]uint16](), NewMap[map[int]uint16])
	factoriesMapped.Store(reflect.TypeFor[map[int]uint32](), NewMap[map[int]uint32])
	factoriesMapped.Store(reflect.TypeFor[map[int]uint64](), NewMap[map[int]uint64])
	factoriesMapped.Store(reflect.TypeFor[map[int]float32](), NewMap[map[int]float32])
	factoriesMapped.Store(reflect.TypeFor[map[int]float64](), NewMap[map[int]float64])
	factoriesMapped.Store(reflect.TypeFor[map[int]string](), NewMap[map[int]string])

	// map[int8]x
	factoriesMapped.Store(reflect.TypeFor[map[int8]bool](), NewMap[map[int8]bool])
	factoriesMapped.Store(reflect.TypeFor[map[int8]int](), NewMap[map[int8]int])
	factoriesMapped.Store(reflect.TypeFor[map[int8]int8](), NewMap[map[int8]int8])
	factoriesMapped.Store(reflect.TypeFor[map[int8]int16](), NewMap[map[int8]int16])
	factoriesMapped.Store(reflect.TypeFor[map[int8]int32](), NewMap[map[int8]int32])
	factoriesMapped.Store(reflect.TypeFor[map[int8]int64](), NewMap[map[int8]int64])
	factoriesMapped.Store(reflect.TypeFor[map[int8]uint](), NewMap[map[int8]uint])
	factoriesMapped.Store(reflect.TypeFor[map[int8]uint8](), NewMap[map[int8]uint8])
	factoriesMapped.Store(reflect.TypeFor[map[int8]uint16](), NewMap[map[int8]uint16])
	factoriesMapped.Store(reflect.TypeFor[map[int8]uint32](), NewMap[map[int8]uint32])
	factoriesMapped.Store(reflect.TypeFor[map[int8]uint64](), NewMap[map[int8]uint64])
	factoriesMapped.Store(reflect.TypeFor[map[int8]float32](), NewMap[map[int8]float32])
	factoriesMapped.Store(reflect.TypeFor[map[int8]float64](), NewMap[map[int8]float64])
	factoriesMapped.Store(reflect.TypeFor[map[int8]string](), NewMap[map[int8]string])

	// map[int16]x
	factoriesMapped.Store(reflect.TypeFor[map[int16]bool](), NewMap[map[int16]bool])
	factoriesMapped.Store(reflect.TypeFor[map[int16]int](), NewMap[map[int16]int])
	factoriesMapped.Store(reflect.TypeFor[map[int16]int8](), NewMap[map[int16]int8])
	factoriesMapped.Store(reflect.TypeFor[map[int16]int16](), NewMap[map[int16]int16])
	factoriesMapped.Store(reflect.TypeFor[map[int16]int32](), NewMap[map[int16]int32])
	factoriesMapped.Store(reflect.TypeFor[map[int16]int64](), NewMap[map[int16]int64])
	factoriesMapped.Store(reflect.TypeFor[map[int16]uint](), NewMap[map[int16]uint])
	factoriesMapped.Store(reflect.TypeFor[map[int16]uint8](), NewMap[map[int16]uint8])
	factoriesMapped.Store(reflect.TypeFor[map[int16]uint16](), NewMap[map[int16]uint16])
	factoriesMapped.Store(reflect.TypeFor[map[int16]uint32](), NewMap[map[int16]uint32])
	factoriesMapped.Store(reflect.TypeFor[map[int16]uint64](), NewMap[map[int16]uint64])
	factoriesMapped.Store(reflect.TypeFor[map[int16]float32](), NewMap[map[int16]float32])
	factoriesMapped.Store(reflect.TypeFor[map[int16]float64](), NewMap[map[int16]float64])
	factoriesMapped.Store(reflect.TypeFor[map[int16]string](), NewMap[map[int16]string])

	// map[int32]x
	factoriesMapped.Store(reflect.TypeFor[map[int32]bool](), NewMap[map[int32]bool])
	factoriesMapped.Store(reflect.TypeFor[map[int32]int](), NewMap[map[int32]int])
	factoriesMapped.Store(reflect.TypeFor[map[int32]int8](), NewMap[map[int32]int8])
	factoriesMapped.Store(reflect.TypeFor[map[int32]int16](), NewMap[map[int32]int16])
	factoriesMapped.Store(reflect.TypeFor[map[int32]int32](), NewMap[map[int32]int32])
	factoriesMapped.Store(reflect.TypeFor[map[int32]int64](), NewMap[map[int32]int64])
	factoriesMapped.Store(reflect.TypeFor[map[int32]uint](), NewMap[map[int32]uint])
	factoriesMapped.Store(reflect.TypeFor[map[int32]uint8](), NewMap[map[int32]uint8])
	factoriesMapped.Store(reflect.TypeFor[map[int32]uint16](), NewMap[map[int32]uint16])
	factoriesMapped.Store(reflect.TypeFor[map[int32]uint32](), NewMap[map[int32]uint32])
	factoriesMapped.Store(reflect.TypeFor[map[int32]uint64](), NewMap[map[int32]uint64])
	factoriesMapped.Store(reflect.TypeFor[map[int32]float32](), NewMap[map[int32]float32])
	factoriesMapped.Store(reflect.TypeFor[map[int32]float64](), NewMap[map[int32]float64])
	factoriesMapped.Store(reflect.TypeFor[map[int32]string](), NewMap[map[int32]string])

	// map[int64]x
	factoriesMapped.Store(reflect.TypeFor[map[int64]bool](), NewMap[map[int64]bool])
	factoriesMapped.Store(reflect.TypeFor[map[int64]int](), NewMap[map[int64]int])
	factoriesMapped.Store(reflect.TypeFor[map[int64]int8](), NewMap[map[int64]int8])
	factoriesMapped.Store(reflect.TypeFor[map[int64]int16](), NewMap[map[int64]int16])
	factoriesMapped.Store(reflect.TypeFor[map[int64]int32](), NewMap[map[int64]int32])
	factoriesMapped.Store(reflect.TypeFor[map[int64]int64](), NewMap[map[int64]int64])
	factoriesMapped.Store(reflect.TypeFor[map[int64]uint](), NewMap[map[int64]uint])
	factoriesMapped.Store(reflect.TypeFor[map[int64]uint8](), NewMap[map[int64]uint8])
	factoriesMapped.Store(reflect.TypeFor[map[int64]uint16](), NewMap[map[int64]uint16])
	factoriesMapped.Store(reflect.TypeFor[map[int64]uint32](), NewMap[map[int64]uint32])
	factoriesMapped.Store(reflect.TypeFor[map[int64]uint64](), NewMap[map[int64]uint64])
	factoriesMapped.Store(reflect.TypeFor[map[int64]float32](), NewMap[map[int64]float32])
	factoriesMapped.Store(reflect.TypeFor[map[int64]float64](), NewMap[map[int64]float64])
	factoriesMapped.Store(reflect.TypeFor[map[int64]string](), NewMap[map[int64]string])

	// map[int64]x
	factoriesMapped.Store(reflect.TypeFor[map[int64]bool](), NewMap[map[int64]bool])
	factoriesMapped.Store(reflect.TypeFor[map[int64]int](), NewMap[map[int64]int])
	factoriesMapped.Store(reflect.TypeFor[map[int64]int8](), NewMap[map[int64]int8])
	factoriesMapped.Store(reflect.TypeFor[map[int64]int16](), NewMap[map[int64]int16])
	factoriesMapped.Store(reflect.TypeFor[map[int64]int32](), NewMap[map[int64]int32])
	factoriesMapped.Store(reflect.TypeFor[map[int64]int64](), NewMap[map[int64]int64])
	factoriesMapped.Store(reflect.TypeFor[map[int64]uint](), NewMap[map[int64]uint])
	factoriesMapped.Store(reflect.TypeFor[map[int64]uint8](), NewMap[map[int64]uint8])
	factoriesMapped.Store(reflect.TypeFor[map[int64]uint16](), NewMap[map[int64]uint16])
	factoriesMapped.Store(reflect.TypeFor[map[int64]uint32](), NewMap[map[int64]uint32])
	factoriesMapped.Store(reflect.TypeFor[map[int64]uint64](), NewMap[map[int64]uint64])
	factoriesMapped.Store(reflect.TypeFor[map[int64]float32](), NewMap[map[int64]float32])
	factoriesMapped.Store(reflect.TypeFor[map[int64]float64](), NewMap[map[int64]float64])
	factoriesMapped.Store(reflect.TypeFor[map[int64]string](), NewMap[map[int64]string])

	// map[uint]x
	factoriesMapped.Store(reflect.TypeFor[map[uint]bool](), NewMap[map[uint]bool])
	factoriesMapped.Store(reflect.TypeFor[map[uint]int](), NewMap[map[uint]int])
	factoriesMapped.Store(reflect.TypeFor[map[uint]int8](), NewMap[map[uint]int8])
	factoriesMapped.Store(reflect.TypeFor[map[uint]int16](), NewMap[map[uint]int16])
	factoriesMapped.Store(reflect.TypeFor[map[uint]int32](), NewMap[map[uint]int32])
	factoriesMapped.Store(reflect.TypeFor[map[uint]int64](), NewMap[map[uint]int64])
	factoriesMapped.Store(reflect.TypeFor[map[uint]uint](), NewMap[map[uint]uint])
	factoriesMapped.Store(reflect.TypeFor[map[uint]uint8](), NewMap[map[uint]uint8])
	factoriesMapped.Store(reflect.TypeFor[map[uint]uint16](), NewMap[map[uint]uint16])
	factoriesMapped.Store(reflect.TypeFor[map[uint]uint32](), NewMap[map[uint]uint32])
	factoriesMapped.Store(reflect.TypeFor[map[uint]uint64](), NewMap[map[uint]uint64])
	factoriesMapped.Store(reflect.TypeFor[map[uint]float32](), NewMap[map[uint]float32])
	factoriesMapped.Store(reflect.TypeFor[map[uint]float64](), NewMap[map[uint]float64])
	factoriesMapped.Store(reflect.TypeFor[map[uint]string](), NewMap[map[uint]string])

	// map[uint8]x
	factoriesMapped.Store(reflect.TypeFor[map[uint8]bool](), NewMap[map[uint8]bool])
	factoriesMapped.Store(reflect.TypeFor[map[uint8]int](), NewMap[map[uint8]int])
	factoriesMapped.Store(reflect.TypeFor[map[uint8]int8](), NewMap[map[uint8]int8])
	factoriesMapped.Store(reflect.TypeFor[map[uint8]int16](), NewMap[map[uint8]int16])
	factoriesMapped.Store(reflect.TypeFor[map[uint8]int32](), NewMap[map[uint8]int32])
	factoriesMapped.Store(reflect.TypeFor[map[uint8]int64](), NewMap[map[uint8]int64])
	factoriesMapped.Store(reflect.TypeFor[map[uint8]uint](), NewMap[map[uint8]uint])
	factoriesMapped.Store(reflect.TypeFor[map[uint8]uint8](), NewMap[map[uint8]uint8])
	factoriesMapped.Store(reflect.TypeFor[map[uint8]uint16](), NewMap[map[uint8]uint16])
	factoriesMapped.Store(reflect.TypeFor[map[uint8]uint32](), NewMap[map[uint8]uint32])
	factoriesMapped.Store(reflect.TypeFor[map[uint8]uint64](), NewMap[map[uint8]uint64])
	factoriesMapped.Store(reflect.TypeFor[map[uint8]float32](), NewMap[map[uint8]float32])
	factoriesMapped.Store(reflect.TypeFor[map[uint8]float64](), NewMap[map[uint8]float64])
	factoriesMapped.Store(reflect.TypeFor[map[uint8]string](), NewMap[map[uint8]string])

	// map[uint16]x
	factoriesMapped.Store(reflect.TypeFor[map[uint16]bool](), NewMap[map[uint16]bool])
	factoriesMapped.Store(reflect.TypeFor[map[uint16]int](), NewMap[map[uint16]int])
	factoriesMapped.Store(reflect.TypeFor[map[uint16]int8](), NewMap[map[uint16]int8])
	factoriesMapped.Store(reflect.TypeFor[map[uint16]int16](), NewMap[map[uint16]int16])
	factoriesMapped.Store(reflect.TypeFor[map[uint16]int32](), NewMap[map[uint16]int32])
	factoriesMapped.Store(reflect.TypeFor[map[uint16]int64](), NewMap[map[uint16]int64])
	factoriesMapped.Store(reflect.TypeFor[map[uint16]uint](), NewMap[map[uint16]uint])
	factoriesMapped.Store(reflect.TypeFor[map[uint16]uint8](), NewMap[map[uint16]uint8])
	factoriesMapped.Store(reflect.TypeFor[map[uint16]uint16](), NewMap[map[uint16]uint16])
	factoriesMapped.Store(reflect.TypeFor[map[uint16]uint32](), NewMap[map[uint16]uint32])
	factoriesMapped.Store(reflect.TypeFor[map[uint16]uint64](), NewMap[map[uint16]uint64])
	factoriesMapped.Store(reflect.TypeFor[map[uint16]float32](), NewMap[map[uint16]float32])
	factoriesMapped.Store(reflect.TypeFor[map[uint16]float64](), NewMap[map[uint16]float64])
	factoriesMapped.Store(reflect.TypeFor[map[uint16]string](), NewMap[map[uint16]string])
	//
	// map[uint32]x
	factoriesMapped.Store(reflect.TypeFor[map[uint32]bool](), NewMap[map[uint32]bool])
	factoriesMapped.Store(reflect.TypeFor[map[uint32]int](), NewMap[map[uint32]int])
	factoriesMapped.Store(reflect.TypeFor[map[uint32]int8](), NewMap[map[uint32]int8])
	factoriesMapped.Store(reflect.TypeFor[map[uint32]int16](), NewMap[map[uint32]int16])
	factoriesMapped.Store(reflect.TypeFor[map[uint32]int32](), NewMap[map[uint32]int32])
	factoriesMapped.Store(reflect.TypeFor[map[uint32]int64](), NewMap[map[uint32]int64])
	factoriesMapped.Store(reflect.TypeFor[map[uint32]uint](), NewMap[map[uint32]uint])
	factoriesMapped.Store(reflect.TypeFor[map[uint32]uint8](), NewMap[map[uint32]uint8])
	factoriesMapped.Store(reflect.TypeFor[map[uint32]uint16](), NewMap[map[uint32]uint16])
	factoriesMapped.Store(reflect.TypeFor[map[uint32]uint32](), NewMap[map[uint32]uint32])
	factoriesMapped.Store(reflect.TypeFor[map[uint32]uint64](), NewMap[map[uint32]uint64])
	factoriesMapped.Store(reflect.TypeFor[map[uint32]float32](), NewMap[map[uint32]float32])
	factoriesMapped.Store(reflect.TypeFor[map[uint32]float64](), NewMap[map[uint32]float64])
	factoriesMapped.Store(reflect.TypeFor[map[uint32]string](), NewMap[map[uint32]string])

	// map[uint64]x
	factoriesMapped.Store(reflect.TypeFor[map[uint64]bool](), NewMap[map[uint64]bool])
	factoriesMapped.Store(reflect.TypeFor[map[uint64]int](), NewMap[map[uint64]int])
	factoriesMapped.Store(reflect.TypeFor[map[uint64]int8](), NewMap[map[uint64]int8])
	factoriesMapped.Store(reflect.TypeFor[map[uint64]int16](), NewMap[map[uint64]int16])
	factoriesMapped.Store(reflect.TypeFor[map[uint64]int32](), NewMap[map[uint64]int32])
	factoriesMapped.Store(reflect.TypeFor[map[uint64]int64](), NewMap[map[uint64]int64])
	factoriesMapped.Store(reflect.TypeFor[map[uint64]uint](), NewMap[map[uint64]uint])
	factoriesMapped.Store(reflect.TypeFor[map[uint64]uint8](), NewMap[map[uint64]uint8])
	factoriesMapped.Store(reflect.TypeFor[map[uint64]uint16](), NewMap[map[uint64]uint16])
	factoriesMapped.Store(reflect.TypeFor[map[uint64]uint32](), NewMap[map[uint64]uint32])
	factoriesMapped.Store(reflect.TypeFor[map[uint64]uint64](), NewMap[map[uint64]uint64])
	factoriesMapped.Store(reflect.TypeFor[map[uint64]float32](), NewMap[map[uint64]float32])
	factoriesMapped.Store(reflect.TypeFor[map[uint64]float64](), NewMap[map[uint64]float64])
	factoriesMapped.Store(reflect.TypeFor[map[uint64]string](), NewMap[map[uint64]string])

	// map[float32]x
	factoriesMapped.Store(reflect.TypeFor[map[float32]bool](), NewMap[map[float32]bool])
	factoriesMapped.Store(reflect.TypeFor[map[float32]int](), NewMap[map[float32]int])
	factoriesMapped.Store(reflect.TypeFor[map[float32]int8](), NewMap[map[float32]int8])
	factoriesMapped.Store(reflect.TypeFor[map[float32]int16](), NewMap[map[float32]int16])
	factoriesMapped.Store(reflect.TypeFor[map[float32]int32](), NewMap[map[float32]int32])
	factoriesMapped.Store(reflect.TypeFor[map[float32]int64](), NewMap[map[float32]int64])
	factoriesMapped.Store(reflect.TypeFor[map[float32]uint](), NewMap[map[float32]uint])
	factoriesMapped.Store(reflect.TypeFor[map[float32]uint8](), NewMap[map[float32]uint8])
	factoriesMapped.Store(reflect.TypeFor[map[float32]uint16](), NewMap[map[float32]uint16])
	factoriesMapped.Store(reflect.TypeFor[map[float32]uint32](), NewMap[map[float32]uint32])
	factoriesMapped.Store(reflect.TypeFor[map[float32]uint64](), NewMap[map[float32]uint64])
	factoriesMapped.Store(reflect.TypeFor[map[float32]float32](), NewMap[map[float32]float32])
	factoriesMapped.Store(reflect.TypeFor[map[float32]float64](), NewMap[map[float32]float64])
	factoriesMapped.Store(reflect.TypeFor[map[float32]string](), NewMap[map[float32]string])

	// map[float64]x
	factoriesMapped.Store(reflect.TypeFor[map[float64]bool](), NewMap[map[float64]bool])
	factoriesMapped.Store(reflect.TypeFor[map[float64]int](), NewMap[map[float64]int])
	factoriesMapped.Store(reflect.TypeFor[map[float64]int8](), NewMap[map[float64]int8])
	factoriesMapped.Store(reflect.TypeFor[map[float64]int16](), NewMap[map[float64]int16])
	factoriesMapped.Store(reflect.TypeFor[map[float64]int32](), NewMap[map[float64]int32])
	factoriesMapped.Store(reflect.TypeFor[map[float64]int64](), NewMap[map[float64]int64])
	factoriesMapped.Store(reflect.TypeFor[map[float64]uint](), NewMap[map[float64]uint])
	factoriesMapped.Store(reflect.TypeFor[map[float64]uint8](), NewMap[map[float64]uint8])
	factoriesMapped.Store(reflect.TypeFor[map[float64]uint16](), NewMap[map[float64]uint16])
	factoriesMapped.Store(reflect.TypeFor[map[float64]uint32](), NewMap[map[float64]uint32])
	factoriesMapped.Store(reflect.TypeFor[map[float64]uint64](), NewMap[map[float64]uint64])
	factoriesMapped.Store(reflect.TypeFor[map[float64]float32](), NewMap[map[float64]float32])
	factoriesMapped.Store(reflect.TypeFor[map[float64]float64](), NewMap[map[float64]float64])
	factoriesMapped.Store(reflect.TypeFor[map[float64]string](), NewMap[map[float64]string])

	// map[string]x
	factoriesMapped.Store(reflect.TypeFor[map[string]bool](), NewMap[map[string]bool])
	factoriesMapped.Store(reflect.TypeFor[map[string]int](), NewMap[map[string]int])
	factoriesMapped.Store(reflect.TypeFor[map[string]int8](), NewMap[map[string]int8])
	factoriesMapped.Store(reflect.TypeFor[map[string]int16](), NewMap[map[string]int16])
	factoriesMapped.Store(reflect.TypeFor[map[string]int32](), NewMap[map[string]int32])
	factoriesMapped.Store(reflect.TypeFor[map[string]int64](), NewMap[map[string]int64])
	factoriesMapped.Store(reflect.TypeFor[map[string]uint](), NewMap[map[string]uint])
	factoriesMapped.Store(reflect.TypeFor[map[string]uint8](), NewMap[map[string]uint8])
	factoriesMapped.Store(reflect.TypeFor[map[string]uint16](), NewMap[map[string]uint16])
	factoriesMapped.Store(reflect.TypeFor[map[string]uint32](), NewMap[map[string]uint32])
	factoriesMapped.Store(reflect.TypeFor[map[string]uint64](), NewMap[map[string]uint64])
	factoriesMapped.Store(reflect.TypeFor[map[string]float32](), NewMap[map[string]float32])
	factoriesMapped.Store(reflect.TypeFor[map[string]float64](), NewMap[map[string]float64])
	factoriesMapped.Store(reflect.TypeFor[map[string]string](), NewMap[map[string]string])

}

func RegisterFactory(factory ...AutoFactory) {

	factories = append(factory, factories...)
}

func autoResolve(n schema.Schema) (result Bind, ok bool, err error) {

	var fn AutoFactory
	fn, ok = factoriesMapped.Load(n.Type())
	if ok {
		result, ok, err = fn(n)
		if ok || err != nil {
			return
		}
	}

	for _, val := range factories {

		result, ok, err = val(n)
		if err != nil {
			return
		}
		if ok {
			factoriesMapped.Store(n.Type(), val)
			return
		}
	}

	return nil, false, err

}

//func AutoFromReflectType(rt reflect.Type) (result Bind, ok bool, err error) {
//
//	var n schema.Schema
//	n, ok = schema.NewAuto(rt)
//	if !ok {
//		return nil, false, nil
//	}
//
//	return Auto(n)
//
//}

//func AutoOption(n schema.Schema, options ...schema.Traverser) (result Bind, ok bool, err error) {
//
//	result, ok, err = Auto(n)
//	if !ok || err != nil {
//		return nil, false, err
//	}
//
//	err = result.Option(options...)
//	return nil, err == nil, err
//
//}

func AutoFromSchema(n schema.Schema, option ...schema.Traverser) (result Bind, ok bool, err error) {

	result, ok, err = autoResolve(n)
	if !ok || err != nil {
		return nil, false, err
	}

	err = Options(option...)(result) //.OptionRecursive(options...)
	if err != nil {
		return nil, false, err
	}

	return result, true, nil
}

//func AutoFromReflectionOption(rt reflect.Type, options ...schema.Traverser) (result Bind, ok bool, err error) {
//
//	var n schema.Schema
//	n, ok = schema.NewAuto(rt)
//	if !ok {
//		return nil, false, nil
//	}
//
//	result, ok, err = Auto(n)
//	if !ok || err != nil {
//		return nil, false, err
//	}
//
//	err = result.Option(options...)
//	return nil, err == nil, err
//
//}

func AutoFromReflection(rt reflect.Type, options ...schema.Traverser) (result Bind, ok bool, err error) {

	var n schema.Schema
	n, ok = schema.NewAuto(rt)
	if !ok {
		return nil, false, nil
	}

	return AutoFromSchema(n, options...)

	//result, ok, err = autoResolve(n)
	//if !ok || err != nil {
	//	return nil, false, err
	//}
	//
	//err = schema.Traverses(options...)(result)
	//if err != nil {
	//	return nil, false, err
	//}
	//
	//return result, true, nil
}

func AutoFromType[T any](options ...schema.Traverser) (result Bind, ok bool, err error) {

	return AutoFromReflection(reflect.TypeFor[T](), options...)
}
