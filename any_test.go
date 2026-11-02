package binder

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/alumigo/container"
	"github.com/alumigo/conversion"
	"github.com/alumigo/function"
	"github.com/alumigo/schema"
	"github.com/alumigo/sonic/data"
	"github.com/alumigo/validator"
	"github.com/stretchr/testify/assert"
)

func TestAny(t *testing.T) {

	t.Parallel()

	testCases := []struct {
		name     string
		error    error
		bindFn   func(*Any)
		instance any
		expect   any
		source   container.GetAny
		isSet    bool
		settable bool
	}{
		{
			name:  "direct",
			isSet: true,
			instance: func() any {
				var a any
				return &a
			}(),
			expect:   "str",
			settable: true,
			bindFn: func(binder *Any) {

			},
			source: func() container.GetAny {
				return container.NewValue("str")
			}(),
		},
		{
			name:  "json conversion",
			isSet: true,
			instance: func() any {
				var a any
				return &a
			}(),
			expect:   "str",
			settable: true,
			bindFn: func(binder *Any) {

				_ = binder.Traverse(func(node schema.Schema) error {
					b := node.(Bind)
					b.AddConversions([]conversion.ConversionAny{
						conversion.NewPointerDereference[any, time.Time](
							conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
						),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					})
					return nil
				})
			},
			source: func() container.GetAny {
				result, err := data.NewJsonFromValue("str")
				assert.NoError(t, err)
				return result
			}(),
		},
		{
			name:  "not settable",
			isSet: true,
			instance: func() any {
				var a any
				return a
			}(),
			settable: false,
		},
		{
			name:  "validator valid",
			isSet: true,
			instance: func() any {
				var a any
				return &a
			}(),
			expect: []any{
				"a", "b", "c",
			},
			settable: true,
			bindFn: func(binder *Any) {

				_ = binder.Traverse(func(node schema.Schema) error {
					b := node.(Bind)
					b.AddConversions([]conversion.ConversionAny{
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					})
					return nil
				})

				binder.AddValidators([]validator.ValidatorAny{
					validator.NewSliceLength[[]any](validator.NewMinimum[int](1, false)),
				})

				assert.Equal(t, 1, len(binder.Validator))
			},
			source: func() container.GetAny {

				result, err := data.NewJsonFromValue([]any{
					"a", "b", "c",
				})
				assert.NoError(t, err)
				return result
			}(),
		},
		{
			name:  "validator invalid",
			isSet: false,
			instance: func() any {
				var a any
				return &a
			}(),
			expect: []any{
				"a", "b", "c",
			},
			settable: true,
			bindFn: func(binder *Any) {

				_ = binder.Traverse(func(node schema.Schema) error {
					b := node.(Bind)
					b.AddConversions([]conversion.ConversionAny{
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					})
					return nil
				})

				binder.AddValidators([]validator.ValidatorAny{
					validator.NewSliceLength[[]any](validator.NewMinimum[int](4, false)),
				})

				assert.Equal(t, 1, len(binder.Validator))

			},
			error: validator.NewErrorValidator(
				validator.NewSliceLength[[]any](validator.NewMinimum[int](4, false)),
				[]any{
					"a", "b", "c",
				},
				validator.NewErrorValidator(
					validator.NewMinimum[int](4, false),
					3,
					nil,
				),
			),

			source: func() container.GetAny {

				result, err := data.NewJsonFromValue([]string{
					"a", "b", "c",
				})
				assert.NoError(t, err)
				return result
			}(),
		},
		{
			name:  "converted",
			isSet: true,
			instance: func() any {
				var a any
				return &a
			}(),
			expect: []string{
				"a", "b", "c",
			},
			settable: true,
			bindFn: func(binder *Any) {

				_ = binder.Traverse(func(node schema.Schema) error {
					b := node.(Bind)
					b.AddConversions([]conversion.ConversionAny{
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					})
					b.AddConversions([]conversion.ConversionAny{
						conversion.NewWrapAnyResult[any, []string](
							conversion.NewWrapAnySource[string, []string](conversion.NewSliceFromString[[]string](",")),
						),
					})
					return nil
				})
			},
			source: func() container.GetAny {

				result, err := data.NewJsonFromValue("a,b,c")
				assert.NoError(t, err)
				return result
			}(),
		},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			t.Parallel()
			var data any
			binder, ok, err := AutoFromReflection(reflect.TypeOf(&data).Elem())
			assert.NoError(t, err)
			assert.Equal(t, ok, true)

			err = OptionRecursive(Options(
				OptionTagKey([]string{"json"}),
				OptionConversion(conversion.Json()...),
			))(binder)
			//err = binder.OptionRecursive(
			//	OptionTagKey([]string{"json"}),
			//	OptionConversion(conversion.Json()...),
			//)
			assert.NoError(t, err)

			if testCase.bindFn != nil {
				testCase.bindFn(binder.(*Any))
			}

			settable := binder.IsSettable(testCase.instance)
			assert.Equal(t, testCase.settable, settable)
			if !settable {
				return
			}

			ok, err = binder.SetAny(testCase.instance, testCase.source)

			if testCase.error != nil {

				assert.Equal(t, testCase.isSet, ok)
				assert.Equal(t, testCase.error, err)

			} else {

				assert.Equal(t, testCase.isSet, ok)
				assert.NoError(t, err)

				assert.Equal(t, reflect.ValueOf(testCase.instance).Elem().Interface(), testCase.expect)
			}

		})
	}

}
