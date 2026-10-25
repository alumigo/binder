package binder

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/alumigo/container"
	"github.com/alumigo/conversion"
	"github.com/alumigo/schema"
	"github.com/alumigo/sonic/data"
	"github.com/stretchr/testify/assert"
)

func TestAllVsNativeJson(t *testing.T) {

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
			name:  "all registered",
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
			name:  "all unregistered",
			isSet: true,
			instance: func() any {
				return &TestStructMain{}
			},
			bind: func() Bind {

				Node, ok := schema.NewStruct(reflect.TypeOf(TestStructMain{}))
				assert.Equal(t, ok, true)

				str, ok, err := AutoFromSchema(Node, OptionRecursive(OptionTagKey([]string{"json"})))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				err = str.Traverse(func(n schema.Schema) error {
					bind, ok := n.(Bind)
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
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			t.Parallel()

			target := testCase.instance()
			N := testCase.bind
			ok, err := N.SetAny(target, testCase.source)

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
