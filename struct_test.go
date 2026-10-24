package binder

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/alumigo/container"
	"github.com/alumigo/conversion"
	"github.com/alumigo/schema"
	"github.com/alumigo/sonic/data"
	"github.com/alumigo/validator"
	"github.com/stretchr/testify/assert"
)

func TestStruct(t *testing.T) {

	t.Parallel()

	testCases := []struct {
		name     string
		error    error
		bind     Bind
		instance func() any
		source   container.GetAny
		isSet    bool
	}{
		{
			name:  "success",
			isSet: true,
			instance: func() any {
				return &TestStructRegistered{}
			},
			bind: func() Bind {

				Node, ok := schema.NewStruct(reflect.TypeOf(TestStructRegistered{}))
				assert.Equal(t, ok, true)

				str, ok, err := AutoOptionRecursive(Node, OptionTagKey([]string{"json"}))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				err = str.OptionRecursive(func(node schema.Schema) error {
					bind, ok := node.(Bind)
					if ok {
						bind.AddConversions(conversion.Json())
					}
					return nil
				})
				assert.NoError(t, err)
				return str

			}(),
			source: func() container.GetAny {
				result, err := data.NewJson(testBasic)
				assert.NoError(t, err)
				return result
			}(),
		},
		{
			name:  "validated valid",
			isSet: true,
			instance: func() any {
				return &TestStructRegistered{}
			},
			bind: func() Bind {

				Node, ok := schema.NewStruct(reflect.TypeOf(TestStructRegistered{}))
				assert.Equal(t, ok, true)

				str, ok, err := AutoOptionRecursive(Node, OptionTagKey([]string{"json"}))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				err = str.OptionRecursive(OptionConversion(conversion.Json()...))
				assert.NoError(t, err)

				err = str.OptionRecursive(OptionValidator(validator.NewCallback(func(t TestStructRegistered) error {
					return validator.NewMinimum[int](1, true).Validate(*t.Int)

				})))
				assert.NoError(t, err)

				return str

			}(),
			source: func() container.GetAny {
				result, err := data.NewJson(testBasic)
				assert.NoError(t, err)
				return result
			}(),
		},
		{
			name:  "validated invalid",
			isSet: false,
			instance: func() any {
				return &TestStructRegistered{}
			},
			bind: func() Bind {

				Node, ok := schema.NewStruct(reflect.TypeOf(TestStructRegistered{}))
				assert.Equal(t, ok, true)

				str, ok, err := AutoOptionRecursive(Node, OptionTagKey([]string{"json"}))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				err = str.OptionRecursive(OptionConversion(conversion.Json()...))
				assert.NoError(t, err)

				err = str.OptionRecursive(OptionValidator(validator.NewCallback(func(t TestStructRegistered) error {
					return validator.NewMinimum[int](1, false).Validate(*t.Int)

				})))
				assert.NoError(t, err)

				return str

			}(),
			source: func() container.GetAny {
				result, err := data.NewJson(testBasic)
				assert.NoError(t, err)
				return result
			}(),
			error: validator.NewMinimum[int](1, false).Validate(1),
		},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			t.Parallel()

			target := testCase.instance().(*TestStructRegistered)

			ok, err := testCase.bind.(*Struct[TestStructRegistered]).Set(target, testCase.source)

			if testCase.error != nil {

				assert.Equal(t, testCase.isSet, ok)
				assert.Equal(t, testCase.error, err)

			} else {

				assert.Equal(t, testCase.isSet, ok)
				assert.NoError(t, err)

				instanceJson := testCase.instance()
				err = json.Unmarshal(testBasic, instanceJson)
				assert.NoError(t, err)
				assert.Equal(t, target, instanceJson)
			}

		})
	}

}
