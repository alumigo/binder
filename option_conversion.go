package binder

import (
	"github.com/alumigo/conversion"
	"github.com/alumigo/schema"
)

func OptionConversion(Conversions ...conversion.ConversionAny) schema.Traverser {

	return schema.NodeOf(func(bind Bind) error {

		bind.AddConversions(Conversions...)

		return nil
	})

}
