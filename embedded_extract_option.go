package binder

import (
	"github.com/alumigo/binder/addressable"
	"github.com/alumigo/schema"
)

type EmbeddedOption interface {
	EmbeddedOption() []addressable.Option
}

func EmbeddedOptionExtractor(a any) ([]addressable.Option, bool) {

	v, ok := a.(EmbeddedOption)
	if ok {
		return v.EmbeddedOption(), true
	}

	return nil, false
}

func OptionEmbedded(node schema.Schema) error {

	return schema.EmbeddedOptionType(EmbeddedOptionExtractor)(node)
}

func OptionEmbeddedStructField(node schema.Schema) error {

	return schema.EmbeddedOptionStructField(EmbeddedOptionExtractor)(node)
}
