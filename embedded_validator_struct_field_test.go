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

	"github.com/alumigo/validator"
	errors2 "github.com/alumigo/validator/errors"
	"github.com/stretchr/testify/assert"
)

type TestValidatorStructFieldStruct struct {
	Primitive string         `json:"primitive"`
	Slice     []int          `json:"slice"`
	Map       map[int]string `json:"map"`
}

func (this *TestValidatorStructFieldStruct) EmbeddedValidator(any) ([]addressable.Validator, error) {

	return []addressable.Validator{
		addressable.NewValidator(&this.Primitive,
			validator.NewStringsLength(validator.NewMinimum(5, true)),
		),

		addressable.NewValidator(&this.Slice,
			validator.NewSlice[[]int](validator.NewMinimum(0, true)),
			validator.NewSliceLength[[]int](validator.NewMaximum(5, true)),
		),
	}, nil
}

func TestValidatorStructField(t *testing.T) {

	t.Parallel()

	var bind BinderAny

	{
		iface := TestValidatorStructFieldStruct{}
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
			isSet: true,
			expect: &TestValidatorStructFieldStruct{
				Primitive: "abcd",
				Slice:     []int{1, 2, 3, 4, 5, 6},
			},
			source: map[string]any{
				"primitive": "abcd",
				"slice":     []int{1, 2, 3, 4, 5, 6},
			},
			error: errors.Map{
				"primitive": errors2.NewValidator(validator.NewStringsLength(validator.NewMinimum(5, true)), "abcd",
					errors2.NewValidator(validator.NewMinimum(5, true), 4, nil),
				),
				"slice": errors2.NewValidator(validator.NewSliceLength[[]int](validator.NewMaximum(5, true)), []int{1, 2, 3, 4, 5, 6},
					errors2.NewValidator(validator.NewMaximum(5, true), 6, nil),
				),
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

			target := &TestValidatorStructFieldStruct{}

			ok, err := bind.SetAny(target, source)
			assert.Equal(t, testCase.isSet, ok)
			if err != nil {

				assert.Equal(t, testCase.error, err)

			} else {

				assert.NoError(t, err)

				assert.Equal(t, target, testCase.expect)
			}

			if err == nil {

				err = bind.ValidateAny(reflect.ValueOf(target).Elem().Interface())

				if err != nil {

					assert.Equal(t, testCase.isSet, ok)
					assert.Equal(t, testCase.error, err)
				}

				if testCase.error != nil {

					assert.Error(t, err)
				}
			}

		})
	}

}
