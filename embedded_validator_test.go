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

type TestValidatorStruct struct {
	Primitive string         `json:"primitive"`
	Slice     []int          `json:"slice"`
	Map       map[int]string `json:"map"`
}

func (this *TestValidatorStruct) EmbeddedValidator(any) []addressable.Validator {

	return []addressable.Validator{
		addressable.NewValidator(this,
			validator.NewCallback[TestValidatorStruct](
				func(data TestValidatorStruct) error {

					return errors.NewMap(map[any]error{
						"primitive": validator.NewStringsLength(validator.NewMinimum(5, true)).Validate(data.Primitive),
						"slice": validator.ValidatorsAny{
							validator.NewSlice[[]int](validator.NewMinimum(0, true)),
							validator.NewSliceLength[[]int](validator.NewMaximum(5, true)),
						}.ValidateAny(data.Slice),
					})
				},
			),
		),
	}
}

func TestValidator(t *testing.T) {

	t.Parallel()

	var bind Bind

	{
		iface := TestValidatorStruct{}
		Node, ok := schema.NewAuto(reflect.TypeOf(iface))
		assert.Equal(t, ok, true)

		var err error
		bind, ok, err = AutoFromSchema(Node, OptionTagKey([]string{"json"}))
		assert.NoError(t, err)
		assert.Equal(t, ok, true)

		err = bind.Traverse(func(bind schema.Schema) error {

			b, ok := bind.(Bind)
			if ok {
				b.AddConversions(conversion.Json()...)
			}
			return nil
		})
		assert.NoError(t, err)

		//err = bind.Option(OptionEmbeddedValidator)
		err = OptionEmbeddedValidator(bind)
		assert.NoError(t, err)
	}

	testCases := []struct {
		name   string
		error  error
		expect *TestValidatorStruct
		source any
		isSet  bool
	}{
		{
			name:  "valid",
			isSet: true,
			expect: &TestValidatorStruct{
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
			expect: &TestValidatorStruct{
				Primitive: "abcd",
				Slice:     []int{1, 2, 3, 4, 5, 6},
			},
			source: map[string]any{
				"primitive": "abcd",
				"slice":     []int{1, 2, 3, 4, 5, 6},
			},
			error: errors.Map{
				"primitive": validator.NewErrorValidator(validator.NewStringsLength(validator.NewMinimum(5, true)), "abcd",
					validator.NewErrorValidator(validator.NewMinimum(5, true), 4, nil),
				),
				"slice": validator.NewErrorValidator(
					validator.NewSliceLength[[]int](
						validator.NewMaximum(5, true),
					),
					[]int{1, 2, 3, 4, 5, 6},
					validator.NewErrorValidator(
						validator.NewMaximum(5, true), 6, nil,
					),
				),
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

			target := &TestValidatorStruct{}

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
