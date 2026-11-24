package binder

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/alumigo/container"
	"github.com/alumigo/conversion"
	"github.com/alumigo/http_server/data"
	"github.com/alumigo/schema"

	"github.com/alumigo/validator"
	"github.com/stretchr/testify/assert"
)

func TestStruct(t *testing.T) {

	t.Parallel()

	testCases := []struct {
		name        string
		error       error
		bind        Bind
		instance    func() any
		source      container.GetAny
		isSet       bool
		expectValue any
	}{
		{
			name:  "success direct",
			isSet: true,
			instance: func() any {
				return &TestStructRegistered{}
			},
			bind: func() Bind {

				str, ok, err := AutoFromType[TestStructRegistered]()
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				return str

			}(),
			source: container.NewValue(TestStructRegistered{
				Int:    new(1),
				Uint64: new(uint64(1)),
			}),
			expectValue: &TestStructRegistered{
				Int:    new(1),
				Uint64: new(uint64(1)),
			},
		},
		{
			name:  "success json",
			isSet: true,
			instance: func() any {
				return &TestStructRegistered{}
			},
			bind: func() Bind {

				Node, ok := schema.NewStruct(reflect.TypeOf(TestStructRegistered{}))
				assert.Equal(t, ok, true)

				str, ok, err := AutoFromSchema(Node, OptionRecursive(OptionTagKey([]string{"json"})))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				err = str.Traverse(func(node schema.Schema) error {
					bind, ok := node.(Bind)
					if ok {
						bind.AddConversions(conversion.Json()...)
					}
					return nil
				})
				assert.NoError(t, err)
				return str

			}(),
			source: func() container.GetAny {
				result, err := data.NewJsonDefault(testBasic)
				assert.NoError(t, err)
				return result
			}(),
			expectValue: func() *TestStructRegistered {
				instanceJson := &TestStructRegistered{}
				assert.NoError(t, json.Unmarshal(testBasic, instanceJson))
				return instanceJson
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

				str, ok, err := AutoFromSchema(Node, OptionRecursive(OptionTagKey([]string{"json"})))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				err = str.Traverse(OptionConversion(conversion.Json()...))
				assert.NoError(t, err)

				err = str.Traverse(OptionValidator(validator.NewCallback(func(t TestStructRegistered) error {
					return validator.NewMinimum[int](1, true).Validate(*t.Int)

				})))
				assert.NoError(t, err)

				return str

			}(),
			source: func() container.GetAny {
				result, err := data.NewJsonDefault(testBasic)
				assert.NoError(t, err)
				return result
			}(),
			expectValue: func() *TestStructRegistered {
				instanceJson := &TestStructRegistered{}
				assert.NoError(t, json.Unmarshal(testBasic, instanceJson))
				return instanceJson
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

				str, ok, err := AutoFromSchema(Node, OptionTagKey([]string{"json"}))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				err = str.Traverse(OptionConversion(conversion.Json()...))
				assert.NoError(t, err)

				err = str.Traverse(OptionValidator(validator.NewCallback(func(t TestStructRegistered) error {
					return validator.NewMinimum[int](1, false).Validate(*t.Int)

				})))
				assert.NoError(t, err)

				return str

			}(),
			source: func() container.GetAny {
				result, err := data.NewJsonDefault(testBasic)
				assert.NoError(t, err)
				return result
			}(),
			error: validator.NewMinimum[int](1, false).Validate(1),
			expectValue: func() *TestStructRegistered {
				instanceJson := &TestStructRegistered{}
				assert.NoError(t, json.Unmarshal(testBasic, instanceJson))
				return instanceJson
			}(),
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

				assert.Equal(t, testCase.expectValue, target)
			}

		})
	}

}
