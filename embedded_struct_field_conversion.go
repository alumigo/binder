package binder

import (
	"github.com/alumigo/binder/addressable"
	"github.com/alumigo/schema"
	"github.com/alumigo/schema/option"
)

// EmbeddedStructFieldConversion
// defines an interface for types providing embedded conversions to work with addressable.Conversion.
type EmbeddedStructFieldConversion interface {
	EmbeddedConversion() []addressable.Conversion
}

func EmbeddedConversionExtractor(a any) ([]addressable.Conversion, bool) {

	v, ok := a.(EmbeddedStructFieldConversion)
	if ok {
		return v.EmbeddedConversion(), true
	}

	return nil, false
}

func OptionEmbeddedConversion(n schema.Schema) error {

	return schema.EmbeddedTypeExtractor(EmbeddedConversionExtractor, func(field schema.Schema, conversion addressable.Conversion) error {

		return option.NodeOf(func(n Bind) error {

			n.AddConversions(conversion.Conversions())

			return nil

		})(field)

	})(n)

}

func OptionEmbeddedConversionStructField(n schema.Schema) error {

	return schema.EmbeddedStructFieldTypeExtractor(EmbeddedConversionExtractor, func(field schema.Schema, t addressable.Conversion) error {

		return option.NodeOf(func(n Bind) error {

			n.AddConversions(t.Conversions())
			return nil

		})(field)

	})(n)

}
