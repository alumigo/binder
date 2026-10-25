package binder

import (
	"github.com/alumigo/schema"
	"github.com/fatih/structtag"
	"github.com/gookit/goutil/arrutil"
)

func OptionTagKey(tags []string) schema.Traverser {

	return func(b schema.Schema) error {

		Str, ok := b.(schema.StructSchema)
		if !ok {
			return nil
		}

		for i := range Str.Fields(true) {

			field := Str.Field(i)

			parsed, err := structtag.Parse(string(field.Field().Tag))
			if err != nil {
				return err
			}

			result := arrutil.Map(parsed.Tags(), func(input *structtag.Tag) (target string, find bool) {

				ok = arrutil.In(input.Key, tags)
				if !ok {
					return
				}

				return input.Name, true
			})

			field.SetNames(result)
		}

		return nil
	}
}
