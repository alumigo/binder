package binder

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/alumigo/binder/addressable"
	"github.com/alumigo/container"
	"github.com/alumigo/conversion"
	errors2 "github.com/alumigo/errors"
	"github.com/alumigo/function"
	"github.com/alumigo/http_server/data"
	"github.com/alumigo/validator"
	"github.com/alumigo/validator/errors"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

type TestNamedString string

type TestPrimitiveInStruct struct {
	Children TestPrimitiveInStructChildren
}
type TestPrimitiveInStructChildren struct {
	Primitive TestNamedString
}

func (this *TestPrimitiveInStructChildren) EmbeddedConversion(any) ([]addressable.Conversion, error) {

	return []addressable.Conversion{
		addressable.NewConversion[TestNamedString](&this.Primitive,
			conversion.NewWrapAnySource[string, TestNamedString](conversion.NewStringApproximate[TestNamedString]()),
		),
	}, nil
}

func TestPrimitiveStringAny(t *testing.T) {

	t.Parallel()

	testCases := []struct {
		name     string
		error    error
		bindFn   func() BinderAny
		instance any
		expect   any
		source   container.GetAny
		isSet    bool
		settable bool
	}{
		{
			name:     "success named direct",
			isSet:    true,
			instance: new(TestNamedString("")),
			expect:   new(TestNamedString("a")),
			settable: true,
			bindFn: func() BinderAny {

				binder, ok, err := AutoFromReflection(reflect.TypeOf(TestNamedString("")))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				return binder

			},
			source: container.NewValue[TestNamedString]("a"),
		},
		{
			name:     "success named from string",
			isSet:    true,
			instance: new(TestNamedString("")),
			expect:   new(TestNamedString("a")),
			settable: true,
			bindFn: func() BinderAny {

				binder, ok, err := AutoFromReflection(reflect.TypeOf(TestNamedString("")))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				return binder

			},
			source: container.NewValue("a"),
		},
		{
			name:     "success converted to string",
			isSet:    true,
			instance: new(TestNamedString("")),
			expect:   new(TestNamedString("1")),
			settable: true,
			bindFn: func() BinderAny {

				binder, ok, err := AutoFromReflection(reflect.TypeOf(TestNamedString("")))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				err = binder.Traverse(Options(
					OptionConversion(
						conversion.NewStringFromInteger(),
					),
				))

				return binder

			},
			source: container.NewValue(1),
		},
		{
			name:     "success field struct",
			isSet:    true,
			instance: &TestPrimitiveInStruct{},
			expect: &TestPrimitiveInStruct{
				Children: TestPrimitiveInStructChildren{
					Primitive: "a",
				},
			},
			settable: true,
			bindFn: func() BinderAny {

				b, ok, err := AutoFromReflection(reflect.TypeOf(TestPrimitiveInStruct{}))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				err = b.Traverse(Options(
					OptionEmbeddedValidator,
					OptionEmbeddedValidatorStructField,
					OptionEmbeddedConversion,
					OptionEmbeddedConversionStructField,
				))

				return b

			},
			source: container.NewMap(map[string]any{
				"Children": container.NewMap(map[string]any{
					"Primitive": "a",
				}),
			}),
		},
		{
			name:     "success int8 json",
			isSet:    true,
			instance: lo.ToPtr[int8](0),
			expect:   lo.ToPtr[int8](8),
			settable: true,
			bindFn: func() BinderAny {

				binder, ok, err := AutoFromReflection(reflect.TypeOf(int8(0)))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				err = binder.Traverse(Options(
					OptionTagKey([]string{"json"}),
					OptionConversion(conversion.Json()...),
				))

				return binder

			},
			source: func() container.GetAny {

				bytes, err := json.Marshal(8)
				assert.NoError(t, err)

				result, err := data.NewJsonDefault(bytes)
				assert.NoError(t, err)
				return result
			}(),
		},
		{
			name:     "success float32 from json",
			isSet:    true,
			instance: lo.ToPtr[float32](0),
			expect:   lo.ToPtr[float32](10.25),
			settable: true,
			bindFn: func() BinderAny {

				binder, ok, err := AutoFromReflection(reflect.TypeOf(float32(0)))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				err = binder.Traverse(
					Options(
						OptionTagKey([]string{"json"}),
						OptionConversion(conversion.Json()...),
					),
				)

				return binder

			},
			source: func() container.GetAny {

				bytes, err := json.Marshal(10.25)
				assert.NoError(t, err)

				result, err := data.NewJsonDefault(bytes)
				assert.NoError(t, err)
				return result
			}(),
		},
		{
			name:     "invalid type",
			isSet:    false,
			instance: lo.ToPtr(""),
			expect:   lo.ToPtr(""),
			settable: true,
			bindFn: func() BinderAny {

				binder, ok, err := AutoFromReflection(reflect.TypeOf(""))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				err = binder.Traverse(
					Options(
						OptionTagKey([]string{"json"}),
						OptionConversion(conversion.Json()...),
					),
				)

				return binder
			},
			error: errors2.NewTypeFromValue("", []any{}),
			source: func() container.GetAny {

				bytes, err := json.Marshal([]any{
					1, 2,
				})
				assert.NoError(t, err)

				result, err := data.NewJsonDefault(bytes)
				assert.NoError(t, err)
				return result
			}(),
		},
		{
			name:     "not settable",
			isSet:    true,
			instance: "",
			settable: false,
			bindFn: func() BinderAny {

				binder, ok, err := AutoFromReflection(reflect.TypeOf(""))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				err = binder.Traverse(
					Options(
						OptionTagKey([]string{"json"}),
						OptionConversion(conversion.Json()...),
					),
				)

				return binder
			},
		},
		{
			name:     "validator valid",
			isSet:    true,
			instance: lo.ToPtr(""),
			expect:   lo.ToPtr("abcde"),
			settable: true,
			bindFn: func() BinderAny {

				binder, ok, err := AutoFromReflection(reflect.TypeOf(""))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				err = binder.Traverse(
					Options(
						OptionTagKey([]string{"json"}),
						OptionConversion(conversion.Json()...),
					),
				)
				binder.AddValidators(
					validator.NewStringsLength(validator.NewMinimum[int](5, true)),
				)

				return binder
			},

			source: func() container.GetAny {
				bytes := function.ReturnOrPanic(json.Marshal("abcde"))
				result := function.ReturnOrPanic(data.NewJsonDefault(bytes))
				return result
			}(),
		},
		{
			name:     "validator invalid",
			isSet:    true,
			instance: lo.ToPtr(""),
			expect:   lo.ToPtr("abc"),
			settable: true,
			bindFn: func() BinderAny {

				binder, ok, err := AutoFromReflection(reflect.TypeOf(""))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				err = binder.Traverse(
					Options(
						OptionTagKey([]string{"json"}),
						OptionConversion(conversion.Json()...),
					),
				)
				binder.AddValidators(
					validator.NewStringsLength(validator.NewMinimum[int](5, false)),
				)

				return binder
			},
			source: func() container.GetAny {

				bytes, err := json.Marshal("abc")
				assert.NoError(t, err)

				result, err := data.NewJsonDefault(bytes)
				assert.NoError(t, err)
				return result
			}(),
			error: errors.NewValidator(
				validator.NewStringsLength(validator.NewMinimum[int](5, false)),
				"abc",

				errors.NewValidator(
					validator.NewMinimum[int](5, false),
					3,
					nil,
				),
			),
		},
		{
			name:     "converted",
			isSet:    true,
			instance: lo.ToPtr(""),
			expect:   lo.ToPtr("100"),
			settable: true,
			bindFn: func() (binder BinderAny) {

				{
					var ok bool
					var err error
					binder, ok, err = AutoFromReflection(reflect.TypeOf(""))
					assert.NoError(t, err)
					assert.Equal(t, ok, true)
				}

				err := binder.Traverse(
					Options(
						OptionTagKey([]string{"json"}),
						OptionConversion(conversion.Json()...),
					),
				)
				assert.NoError(t, err)

				binder.AddConversions(
					conversion.NewStringFromFloatAll(),
				)

				return binder
			},
			source: func() container.GetAny {
				bytes := function.ReturnOrPanic(json.Marshal(100))
				result := function.ReturnOrPanic(data.NewJsonDefault(bytes))
				return result
			}(),
		},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			t.Parallel()

			binder := testCase.bindFn()

			settable := binder.IsSettable(testCase.instance)
			assert.Equal(t, testCase.settable, settable)
			if !settable {
				return
			}

			ok, err := binder.SetAny(testCase.instance, testCase.source)
			if err != nil {

				assert.Equal(t, testCase.isSet, ok)
				assert.Equal(t, testCase.error, err)

			} else {

				assert.Equal(t, testCase.isSet, ok)
				assert.NoError(t, err)

				assert.Equal(t, testCase.expect, testCase.instance)
			}

			if err == nil {

				err = binder.ValidateAny(reflect.ValueOf(testCase.instance).Elem().Interface())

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

func TestPrimitiveString(t *testing.T) {

	t.Parallel()

	testCases := []struct {
		name     string
		error    error
		bindFn   func() Binder[string]
		instance *string
		expect   *string
		source   container.GetAny
		isSet    bool
		settable bool
	}{
		{
			name:     "validator valid",
			isSet:    true,
			instance: lo.ToPtr(""),
			expect:   lo.ToPtr("abcde"),
			settable: true,
			bindFn: func() Binder[string] {

				binder, ok, err := NewTyped[string]()
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				err = binder.Traverse(
					Options(
						OptionTagKey([]string{"json"}),
						OptionConversion(conversion.Json()...),
					),
				)
				binder.AddValidators(
					validator.NewStringsLength(validator.NewMinimum[int](5, true)),
				)

				return binder
			},

			source: func() container.GetAny {
				bytes := function.ReturnOrPanic(json.Marshal("abcde"))
				result := function.ReturnOrPanic(data.NewJsonDefault(bytes))
				return result
			}(),
		},
		{
			name:     "validator invalid",
			isSet:    true,
			instance: lo.ToPtr(""),
			expect:   lo.ToPtr("abc"),
			settable: true,
			bindFn: func() Binder[string] {

				binder, ok, err := NewTyped[string]()
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				err = binder.Traverse(
					Options(
						OptionTagKey([]string{"json"}),
						OptionConversion(conversion.Json()...),
					),
				)
				binder.AddValidators(
					validator.NewStringsLength(validator.NewMinimum[int](5, false)),
				)

				return binder
			},
			source: func() container.GetAny {

				bytes, err := json.Marshal("abc")
				assert.NoError(t, err)

				result, err := data.NewJsonDefault(bytes)
				assert.NoError(t, err)
				return result
			}(),
			error: errors.NewValidator(
				validator.NewStringsLength(validator.NewMinimum[int](5, false)),
				"abc",

				errors.NewValidator(
					validator.NewMinimum[int](5, false),
					3,
					nil,
				),
			),
		},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			t.Parallel()

			binder := testCase.bindFn()

			settable := binder.IsSettable(testCase.instance)
			assert.Equal(t, testCase.settable, settable)
			if !settable {
				return
			}

			ok, err := binder.Set(testCase.instance, testCase.source)
			if err != nil {

				assert.Equal(t, testCase.isSet, ok)
				assert.Equal(t, testCase.error, err)

			} else {

				assert.Equal(t, testCase.isSet, ok)
				assert.NoError(t, err)

				assert.Equal(t, testCase.expect, testCase.instance)
			}

			if err == nil {

				err = binder.Validate(*testCase.instance)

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
