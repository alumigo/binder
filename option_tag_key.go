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

			buffer := map[string][]string{}

			fieldTags := parsed.Tags()

			for _, tag := range fieldTags {

				ok = arrutil.In(tag.Key, tags)
				if !ok {
					continue
				}

				buffer[tag.Name] = append(buffer[tag.Name], tag.Key)

			}

			results := []schema.FieldName{}
			for _, tag := range fieldTags {

				data, ok2 := buffer[tag.Name]
				if !ok2 {
					continue
				}

				results = append(results, schema.FieldName{
					Name:   tag.Name,
					Labels: data,
				})

			}

			field.SetNames(results)
		}

		return nil
	}
}
