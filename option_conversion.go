package binder

import (
	"github.com/alumigo/conversion"
	"github.com/alumigo/schema"
	"github.com/alumigo/schema/option"
)

func OptionConversion(Conversions ...conversion.ConversionAny) schema.Traverser {

	return option.NodeOf(func(bind Bind) error {

		bind.AddConversions(Conversions)

		return nil
	})

}
