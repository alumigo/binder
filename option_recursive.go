package binder

import "github.com/alumigo/schema"

func OptionRecursive(option schema.Traverser) schema.Traverser {

	return func(schema schema.Schema) error {

		return schema.Traverse(option)
	}
}
