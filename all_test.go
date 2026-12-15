package binder

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/alumigo/container"
	"github.com/alumigo/conversion"
	"github.com/alumigo/errors"
	"github.com/alumigo/http_server/data"
	"github.com/alumigo/schema"
	"github.com/stretchr/testify/assert"
)

import (
	"mime/multipart"

	"github.com/alumigo/binder/addressable"
	"github.com/alumigo/validator"
)

type File struct {
	File *multipart.FileHeader `body:"file"`
}

func NewDocumentScan() *File {
	return &File{}
}

func (this *File) EmbeddedConversion(any) ([]addressable.Conversion, error) {

	return []addressable.Conversion{}, nil
}

func (this *File) EmbeddedValidator(any) ([]addressable.Validator, error) {

	return []addressable.Validator{
		addressable.NewValidator(
			&this.File,
			validator.NewNotNil[multipart.FileHeader](),
		),
	}, nil

}

func TestAllVsNativeJson(t *testing.T) {

	t.Parallel()

	testCases := []struct {
		name     string
		error    error
		bind     BinderAny
		instance func() any
		source   container.GetAny
		isSet    bool
		expected any
	}{
		{
			name:  "all registered",
			isSet: true,
			instance: func() any {
				return &TestStructMain{}
			},
			bind: func() BinderAny {

				Node, ok := schema.NewStruct(reflect.TypeOf(TestStructMain{}))
				assert.Equal(t, ok, true)

				str, ok, err := AutoFromSchema(Node, OptionRecursive(OptionTagKey([]string{"json"})))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				err = str.Traverse(func(node schema.Schema) error {
					bind, ok := node.(BinderAny)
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
			expected: func() any {
				result := &TestStructMain{}
				err := json.Unmarshal(testBasic, result)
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
			bind: func() BinderAny {

				Node, ok := schema.NewStruct(reflect.TypeOf(TestStructMain{}))
				assert.Equal(t, ok, true)

				str, ok, err := AutoFromSchema(Node, OptionRecursive(OptionTagKey([]string{"json"})))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				err = str.Traverse(func(n schema.Schema) error {
					bind, ok := n.(BinderAny)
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
			expected: func() any {
				result := &TestStructMain{}
				err := json.Unmarshal(testBasic, result)
				assert.NoError(t, err)
				return result
			}(),
		},
		{
			name:  "file header",
			isSet: false,
			instance: func() any {
				return &File{}
			},
			bind: func() BinderAny {

				Node, ok := schema.NewStruct(reflect.TypeOf(File{}))
				assert.Equal(t, ok, true)

				str, ok, err := AutoFromSchema(Node, OptionRecursive(Options(
					OptionTagKey([]string{"body"}),
					OptionEmbeddedStructField,
					OptionEmbeddedValidator,
					OptionEmbeddedValidatorStructField,
					OptionEmbeddedConversion,
					OptionEmbeddedConversionStructField,
					OptionConversion(conversion.Json()...),
				)))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				return str

			}(),
			source: func() container.GetAny {
				return container.NewMap(map[string]any{})
			}(),
			expected: func() any {
				return &File{}
			}(),
			error: errors.Map{
				"file": validator.NewNotNil[multipart.FileHeader]().Validate(nil),
			},
		},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			t.Parallel()

			target := testCase.instance()
			ok, err := testCase.bind.SetAny(target, testCase.source)

			if err != nil {

				assert.Equal(t, testCase.isSet, ok)
				assert.Equal(t, testCase.error, err)

			} else {

				assert.Equal(t, testCase.isSet, ok)
				assert.NoError(t, err)

				assert.Equal(t, target, testCase.expected)
			}

			if err == nil {

				err = testCase.bind.ValidateAny(reflect.ValueOf(target).Elem().Interface())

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
