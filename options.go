package binder

import "github.com/alumigo/schema"

func Options(traverser ...schema.Traverser) schema.Traverser {

	return func(s schema.Schema) error {

		for _, t := range traverser {

			err := t(s)
			if err != nil {
				return err
			}
		}

		return nil
	}

}
