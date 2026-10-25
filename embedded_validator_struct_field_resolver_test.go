package binder

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/alumigo/binder/addressable"
	"github.com/alumigo/conversion"
	"github.com/alumigo/errors"
	"github.com/alumigo/schema"
	"github.com/alumigo/sonic/data"
	"github.com/alumigo/validator"
	"github.com/stretchr/testify/assert"
)

type TestValidatorStructFieldStruct struct {
	Primitive string         `json:"primitive"`
	Slice     []int          `json:"slice"`
	Map       map[int]string `json:"map"`
}

func (this *TestValidatorStructFieldStruct) EmbeddedValidator() []addressable.Validator {

	return []addressable.Validator{
		addressable.NewValidator(&this.Primitive,
			validator.NewStringsLength(validator.NewMinimum(5, true)),
		),

		addressable.NewValidator(&this.Slice,
			validator.NewSlice[[]int](validator.NewMinimum(0, true)),
			validator.NewSliceLength[[]int](validator.NewMaximum(5, true)),
		),
	}
}

func TestValidatorStructField(t *testing.T) {

	t.Parallel()

	var bind Bind

	{
		iface := TestValidatorStructFieldStruct{}
		Node, ok := schema.NewAuto(reflect.TypeOf(iface))
		assert.Equal(t, ok, true)

		var err error
		bind, ok, err = AutoFromSchema(Node, OptionTagKey([]string{"json"}))
		assert.NoError(t, err)
		assert.Equal(t, ok, true)

		err = bind.Traverse(func(bind schema.Schema) error {

			b, ok := bind.(Bind)
			if ok {
				b.AddConversions(conversion.Json())
			}
			return nil
		})
		assert.NoError(t, err)

		//err = bind.Option(OptionEmbeddedValidatorStructField)
		err = OptionEmbeddedValidatorStructField(bind)
		assert.NoError(t, err)
	}

	testCases := []struct {
		name   string
		error  error
		expect *TestValidatorStructFieldStruct
		source any
		isSet  bool
	}{
		{
			name:  "valid",
			isSet: true,
			expect: &TestValidatorStructFieldStruct{
				Primitive: "abcdef",
				Slice:     []int{1, 2, 3},
			},
			source: map[string]any{
				"primitive": "abcdef",
				"slice":     []int{1, 2, 3},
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
				"primitive": errors.Errors{
					validator.NewErrorValidator(validator.NewStringsLength(validator.NewMinimum(5, true)), "abcd",
						validator.NewErrorValidator(validator.NewMinimum(5, true), 4, nil),
					),
				},
				"slice": errors.Errors{
					validator.NewErrorValidator(validator.NewSliceLength[[]int](validator.NewMaximum(5, true)), []int{1, 2, 3, 4, 5, 6},
						validator.NewErrorValidator(validator.NewMaximum(5, true), 6, nil),
					),
				},
			},
		},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			t.Parallel()

			bytes, err := json.Marshal(testCase.source)
			assert.NoError(t, err)

			source, err := data.NewJson(bytes)
			assert.NoError(t, err)

			target := &TestValidatorStructFieldStruct{}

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
