package binder

import (
	"reflect"
	"testing"

	"github.com/alumigo/binder/addressable"
	"github.com/alumigo/container"
	"github.com/alumigo/conversion"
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

func TestPrimitiveString(t *testing.T) {

	t.Parallel()

	testCases := []struct {
		name     string
		error    error
		bindFn   func() Bind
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
			bindFn: func() Bind {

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
			bindFn: func() Bind {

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
			bindFn: func() Bind {

				binder, ok, err := AutoFromReflection(reflect.TypeOf(TestNamedString("")))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				err = binder.Traverse(Options(
					//OptionTagKey([]string{"json"}),
					OptionConversion(
						conversion.NewStringFromInteger(),
						//conversion.NewStringApproximate[TestNamedString](),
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
			bindFn: func() Bind {

				b, ok, err := AutoFromReflection(reflect.TypeOf(TestPrimitiveInStruct{}))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				err = b.Traverse(Options(
					OptionEmbeddedValidator,
					OptionEmbeddedValidatorStructField,
					OptionEmbeddedConversion,
					OptionEmbeddedConversionStructField,
					//OptionTagKey([]string{"json"}),

				))

				return b

			},
			source: container.NewMap(map[string]any{
				"Children": container.NewMap(map[string]any{
					"Primitive": "a",
				}),
			}),
		},
		//{
		//	name:     "success int8 json",
		//	isSet:    true,
		//	instance: lo.ToPtr[int8](0),
		//	expect:   lo.ToPtr[int8](8),
		//	settable: true,
		//	bindFn: func() Bind {
		//
		//		binder, ok, err := AutoFromReflection(reflect.TypeOf(int8(0)))
		//		assert.NoError(t, err)
		//		assert.Equal(t, ok, true)
		//
		//		err = binder.Traverse(Options(
		//			OptionTagKey([]string{"json"}),
		//			OptionConversion(conversion.Json()...),
		//		))
		//
		//		return binder
		//
		//	},
		//	source: func() container.GetAny {
		//
		//		bytes, err := json.Marshal(8)
		//		assert.NoError(t, err)
		//
		//		result, err := data.NewJson(bytes)
		//		assert.NoError(t, err)
		//		return result
		//	}(),
		//},
		//{
		//	name:     "success float32 from json",
		//	isSet:    true,
		//	instance: lo.ToPtr[float32](0),
		//	expect:   lo.ToPtr[float32](10.25),
		//	settable: true,
		//	bindFn: func() Bind {
		//
		//		binder, ok, err := AutoFromReflection(reflect.TypeOf(float32(0)))
		//		assert.NoError(t, err)
		//		assert.Equal(t, ok, true)
		//
		//		err = binder.Traverse(
		//			Options(
		//				OptionTagKey([]string{"json"}),
		//				OptionConversion(conversion.Json()...),
		//			),
		//		)
		//
		//		return binder
		//
		//	},
		//	source: func() container.GetAny {
		//
		//		bytes, err := json.Marshal(10.25)
		//		assert.NoError(t, err)
		//
		//		result, err := data.NewJson(bytes)
		//		assert.NoError(t, err)
		//		return result
		//	}(),
		//},
		//{
		//	name:     "invalid json string",
		//	isSet:    false,
		//	instance: lo.ToPtr(""),
		//	expect:   lo.ToPtr(""),
		//	settable: true,
		//	bindFn: func() Bind {
		//
		//		binder, ok, err := AutoFromReflection(reflect.TypeOf(""))
		//		assert.NoError(t, err)
		//		assert.Equal(t, ok, true)
		//
		//		err = binder.Traverse(
		//			Options(
		//				OptionTagKey([]string{"json"}),
		//				OptionConversion(conversion.Json()...),
		//			),
		//		)
		//
		//		return binder
		//	},
		//	error: errors2.NewTypeFromValue("", []any{}),
		//	source: func() container.GetAny {
		//
		//		bytes, err := json.Marshal([]any{
		//			1, 2,
		//		})
		//		assert.NoError(t, err)
		//
		//		result, err := data.NewJson(bytes)
		//		assert.NoError(t, err)
		//		return result
		//	}(),
		//},
		//{
		//	name:     "not settable",
		//	isSet:    true,
		//	instance: "",
		//	settable: false,
		//	bindFn: func() Bind {
		//
		//		binder, ok, err := AutoFromReflection(reflect.TypeOf(""))
		//		assert.NoError(t, err)
		//		assert.Equal(t, ok, true)
		//
		//		err = binder.Traverse(
		//			Options(
		//				OptionTagKey([]string{"json"}),
		//				OptionConversion(conversion.Json()...),
		//			),
		//		)
		//
		//		return binder
		//	},
		//},
		//{
		//	name:     "validator valid",
		//	isSet:    true,
		//	instance: lo.ToPtr(""),
		//	expect:   lo.ToPtr("abcde"),
		//	settable: true,
		//	bindFn: func() Bind {
		//
		//		binder, ok, err := AutoFromReflection(reflect.TypeOf(""))
		//		assert.NoError(t, err)
		//		assert.Equal(t, ok, true)
		//
		//		err = binder.Traverse(
		//			Options(
		//				OptionTagKey([]string{"json"}),
		//				OptionConversion(conversion.Json()...),
		//			),
		//		)
		//		binder.AddValidators([]validator.ValidatorAny{
		//			validator.NewStringsLength(validator.NewMinimum[int](5, true)),
		//		})
		//
		//		return binder
		//	},
		//
		//	source: func() container.GetAny {
		//		bytes := function.ReturnOrPanic(json.Marshal("abcde"))
		//		result := function.ReturnOrPanic(data.NewJson(bytes))
		//		return result
		//	}(),
		//},
		//{
		//	name:     "validator invalid",
		//	isSet:    false,
		//	instance: lo.ToPtr(""),
		//	expect:   lo.ToPtr("abc"),
		//	settable: true,
		//	bindFn: func() Bind {
		//
		//		binder, ok, err := AutoFromReflection(reflect.TypeOf(""))
		//		assert.NoError(t, err)
		//		assert.Equal(t, ok, true)
		//
		//		err = binder.Traverse(
		//			Options(
		//				OptionTagKey([]string{"json"}),
		//				OptionConversion(conversion.Json()...),
		//			),
		//		)
		//		binder.AddValidators([]validator.ValidatorAny{
		//			validator.NewStringsLength(validator.NewMinimum[int](5, false)),
		//		})
		//
		//		return binder
		//	},
		//	source: func() container.GetAny {
		//
		//		bytes, err := json.Marshal("abc")
		//		assert.NoError(t, err)
		//
		//		result, err := data.NewJson(bytes)
		//		assert.NoError(t, err)
		//		return result
		//	}(),
		//	error: errors2.Errors{
		//		validator.NewErrorValidator(
		//			validator.NewStringsLength(validator.NewMinimum[int](5, false)),
		//			"abc",
		//
		//			validator.NewErrorValidator(
		//				validator.NewMinimum[int](5, false),
		//				3,
		//				nil,
		//			),
		//		),
		//	},
		//},
		//{
		//	name:     "converted",
		//	isSet:    true,
		//	instance: lo.ToPtr(""),
		//	expect:   lo.ToPtr("100"),
		//	settable: true,
		//	bindFn: func() (binder Bind) {
		//
		//		{
		//			var ok bool
		//			var err error
		//			binder, ok, err = AutoFromReflection(reflect.TypeOf(""))
		//			assert.NoError(t, err)
		//			assert.Equal(t, ok, true)
		//		}
		//
		//		err := binder.Traverse(
		//			Options(
		//				OptionTagKey([]string{"json"}),
		//				OptionConversion(conversion.Json()...),
		//			),
		//		)
		//		assert.NoError(t, err)
		//
		//		binder.AddConversions([]conversion.ConversionAny{
		//			conversion.NewStringFromFloatAll(),
		//		})
		//
		//		return binder
		//	},
		//	source: func() container.GetAny {
		//		bytes := function.ReturnOrPanic(json.Marshal(100))
		//		result := function.ReturnOrPanic(data.NewJson(bytes))
		//		return result
		//	}(),
		//},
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

			if testCase.error != nil {

				assert.Equal(t, testCase.isSet, ok)
				assert.Equal(t, testCase.error, err)

			} else {

				assert.Equal(t, testCase.isSet, ok)
				assert.NoError(t, err)

				assert.Equal(t, testCase.expect, testCase.instance)
			}

		})
	}

}
