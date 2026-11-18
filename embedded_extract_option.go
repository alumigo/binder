package binder

import (
	"github.com/alumigo/binder/addressable"
	"github.com/alumigo/schema"
)

// EmbeddedOption
// implement to embedded options for extraction and application to a schema.
type EmbeddedOption interface {
	EmbeddedOption(any) []addressable.Option
}

func EmbeddedOptionExtractor(s any, embeddedParam any) ([]addressable.Option, bool) {

	v, ok := s.(EmbeddedOption)
	if ok {
		return v.EmbeddedOption(embeddedParam), true
	}

	return nil, false
}

func OptionEmbedded(node schema.Schema) error {

	return OptionEmbeddedParam(nil)(node)
}

func OptionEmbeddedStructField(node schema.Schema) error {

	return OptionEmbeddedStructFieldParam(nil)(node)
}

func OptionEmbeddedParam(param any) schema.Traverser {

	return schema.EmbeddedOptionType(
		func(a any) ([]addressable.Option, bool) {
			return EmbeddedOptionExtractor(a, nil)
		},
	)
}

func OptionEmbeddedStructFieldParam(param any) schema.Traverser {

	return schema.EmbeddedOptionStructField(
		func(a any) ([]addressable.Option, bool) {
			return EmbeddedOptionExtractor(a, nil)
		},
	)
}
