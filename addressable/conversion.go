package addressable

import (
	"github.com/alumigo/conversion"
	"github.com/alumigo/schema/addressable"
)

// Conversion
// defines an interface combining Addressable properties and a list of conversion configurations.
// To be used by embedded.Conversion, or embedded.StructFieldConversion
type Conversion interface {
	addressable.Addressable
	Conversions() []conversion.ConversionAny
}

type ConversionStd[T any] struct {
	addressable.Addressable
	conversions conversion.Conversions[any, T]
}

func NewConversion[T any](field *T, conversions ...conversion.Conversion[any, T]) *ConversionStd[T] {

	result := &ConversionStd[T]{
		Addressable: addressable.NewPointer(field),
		conversions: conversion.Conversions[any, T](conversions),
	}

	return result
}

func (this *ConversionStd[T]) Conversions() []conversion.ConversionAny {

	return this.conversions.ToAnys()
}
