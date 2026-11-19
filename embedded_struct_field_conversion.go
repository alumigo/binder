package binder

import (
	"github.com/alumigo/binder/addressable"
	"github.com/alumigo/schema"
)

// EmbeddedStructFieldConversion
// defines an interface for types providing embedded conversions to work with addressable.Conversion.
type EmbeddedStructFieldConversion interface {
	EmbeddedConversion(any) []addressable.Conversion
}

func EmbeddedConversionExtractor(source any, embeddedParam any) ([]addressable.Conversion, bool) {

	v, ok := source.(EmbeddedStructFieldConversion)
	if ok {
		return v.EmbeddedConversion(embeddedParam), true
	}

	return nil, false
}

func OptionEmbeddedConversion(s schema.Schema) error {

	return OptionEmbeddedConversionParam(nil)(s)
}

func OptionEmbeddedConversionParam(param any) schema.Traverser {

	return schema.EmbeddedTypeExtractor(
		func(a any) ([]addressable.Conversion, bool) {

			return EmbeddedConversionExtractor(a, param)
		},
		OptionEmbeddedConversionStructHandler,
	)
}

func OptionEmbeddedConversionStructField(n schema.Schema) error {

	return OptionEmbeddedConversionStructFieldParam(nil)(n)
}

func OptionEmbeddedConversionStructFieldParam(param any) schema.Traverser {

	return schema.EmbeddedStructFieldTypeExtractor(
		func(a any) ([]addressable.Conversion, bool) {

			return EmbeddedConversionExtractor(a, param)
		},
		OptionEmbeddedConversionStructHandler,
	)
}

func OptionEmbeddedConversionStructHandler(field schema.Schema, t addressable.Conversion) error {

	return schema.NodeOf(func(n Bind) error {

		n.AddConversions(t.Conversions()...)
		return nil

	})(field)
}
