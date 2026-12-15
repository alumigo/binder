package binder

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/alumigo/binder/addressable"
	"github.com/alumigo/conversion"
	"github.com/alumigo/errors"
	"github.com/alumigo/http_server/data"
	"github.com/alumigo/schema"

	"github.com/stretchr/testify/assert"
)

type StructFieldConversionTest struct {
	Slice []string `json:"slice"`
}

func (this *StructFieldConversionTest) EmbeddedConversion(any) ([]addressable.Conversion, error) {

	return []addressable.Conversion{
		addressable.NewConversion(&this.Slice,
			conversion.NewWrapAnySource[string, []string](conversion.NewSliceFromString[[]string](",")),
		),
	}, nil
}

func TestStructFieldConversion(t *testing.T) {

	t.Parallel()

	var bind BinderAny

	{
		iface := StructFieldConversionTest{}
		Node, ok := schema.NewAuto(reflect.TypeOf(iface))
		assert.Equal(t, ok, true)

		var err error
		bind, ok, err = AutoFromSchema(Node, OptionTagKey([]string{"json"}))
		assert.NoError(t, err)
		assert.Equal(t, ok, true)

		err = bind.Traverse(func(bind schema.Schema) error {

			b, ok := bind.(BinderAny)
			if ok {
				b.AddConversions(conversion.Json()...)
			}
			return nil
		})
		assert.NoError(t, err)

		err = OptionEmbeddedConversionStructField(bind)
		assert.NoError(t, err)
	}

	testCases := []struct {
		name   string
		error  error
		expect *StructFieldConversionTest
		source any
		isSet  bool
	}{
		{
			name:  "valid slice",
			isSet: true,
			expect: &StructFieldConversionTest{
				Slice: []string{"a", "b", "c"},
			},
			source: map[string]any{
				"slice": []string{"a", "b", "c"},
			},
		},
		{
			name:  "valid string",
			isSet: true,
			expect: &StructFieldConversionTest{
				Slice: []string{"a", "b", "c"},
			},
			source: map[string]any{
				"slice": "a,b,c",
			},
		},
		{
			name:  "invalid",
			isSet: false,
			source: map[string]any{
				"primitive": "abcd",
				"slice":     []int{1, 2, 3, 4, 5, 6},
			},
			error: errors.Map{

				"slice": errors.Map{
					0: errors.NewTypeFromValue("", float64(1)),
					1: errors.NewTypeFromValue("", float64(1)),
					2: errors.NewTypeFromValue("", float64(1)),
					3: errors.NewTypeFromValue("", float64(1)),
					4: errors.NewTypeFromValue("", float64(1)),
					5: errors.NewTypeFromValue("", float64(1)),
				},
			},
		},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			t.Parallel()

			bytes, err := json.Marshal(testCase.source)
			assert.NoError(t, err)

			source, err := data.NewJsonDefault(bytes)
			assert.NoError(t, err)

			target := &StructFieldConversionTest{}

			ok, err := bind.SetAny(target, source)

			assert.Equal(t, testCase.isSet, ok)

			if err != nil {

				assert.Equal(t, testCase.error, err)

			} else {

				assert.NoError(t, err)

				assert.Equal(t, target, testCase.expect)
			}

		})
	}

}
