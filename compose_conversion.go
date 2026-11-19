package binder

import "github.com/alumigo/conversion"

type ComposeConversion[T any] struct {
	Conversion conversion.Conversions[any, T]
}

func (this *ComposeConversion[T]) AddConversions(values ...conversion.ConversionAny) {

	this.Conversion.AddAny(values...)
}
