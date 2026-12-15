package binder

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/alumigo/container"
	"github.com/alumigo/conversion"
	"github.com/alumigo/function"
	"github.com/alumigo/http_server/data"
	"github.com/alumigo/schema"
	"github.com/alumigo/validator"
	errors2 "github.com/alumigo/validator/errors"
	"github.com/samber/lo"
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
					b := node.(BinderAny)
					b.AddConversions(
						conversion.NewPointerDereference[any, time.Time](
							conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
						),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					)
					return nil
				})
			},
			source: func() container.GetAny {
				result, err := data.NewJsonFromValueDefault("str")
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
					b := node.(BinderAny)
					b.AddConversions(
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					)
					return nil
				})

				binder.AddValidators(
					validator.NewSliceLength[[]any](validator.NewMinimum[int](1, false)),
				)

				assert.Equal(t, 1, len(binder.Validator))
			},
			source: func() container.GetAny {

				result, err := data.NewJsonFromValueDefault([]any{
					"a", "b", "c",
				})
				assert.NoError(t, err)
				return result
			}(),
		},
		{
			name:  "validator invalid",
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
					b := node.(BinderAny)
					b.AddConversions(
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					)
					return nil
				})

				binder.AddValidators(
					validator.NewSliceLength[[]any](validator.NewMinimum[int](4, false)),
				)

				assert.Equal(t, 1, len(binder.Validator))

			},
			error: errors2.NewValidator(
				validator.NewSliceLength[[]any](validator.NewMinimum[int](4, false)),
				[]any{
					"a", "b", "c",
				},
				errors2.NewValidator(
					validator.NewMinimum[int](4, false),
					3,
					nil,
				),
			),

			source: func() container.GetAny {

				result, err := data.NewJsonFromValueDefault([]string{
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
					b := node.(BinderAny)
					b.AddConversions(
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					)
					b.AddConversions(
						conversion.NewWrapAnyResult[any, []string](
							conversion.NewWrapAnySource[string, []string](conversion.NewSliceFromString[[]string](",")),
						),
					)
					return nil
				})
			},
			source: func() container.GetAny {

				result, err := data.NewJsonFromValueDefault("a,b,c")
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

			if err != nil {

				assert.Equal(t, testCase.isSet, ok)
				assert.Equal(t, testCase.error, err)

			} else {

				assert.Equal(t, testCase.isSet, ok)
				assert.NoError(t, err)

				assert.Equal(t, reflect.ValueOf(testCase.instance).Elem().Interface(), testCase.expect)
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

func TestAnyType(t *testing.T) {

	t.Parallel()

	testCases := []struct {
		name     string
		error    error
		bindFn   func(Binder[any])
		instance *any
		expect   *any
		source   container.GetAny
		isSet    bool
		settable bool
	}{
		{
			name:  "validator valid",
			isSet: true,
			instance: func() *any {
				var a any
				return &a
			}(),
			expect: lo.ToPtr(any([]any{
				"a", "b", "c",
			})),
			settable: true,
			bindFn: func(binder Binder[any]) {

				_ = binder.Traverse(func(node schema.Schema) error {
					b := node.(BinderAny)
					b.AddConversions(
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					)
					return nil
				})

				binder.AddValidators(
					validator.NewSliceLength[[]any](validator.NewMinimum[int](1, false)),
				)

			},
			source: func() container.GetAny {

				result, err := data.NewJsonFromValueDefault([]any{
					"a", "b", "c",
				})
				assert.NoError(t, err)
				return result
			}(),
		},
		{
			name:  "validator invalid",
			isSet: true,
			instance: func() *any {
				var a any
				return &a
			}(),
			expect: lo.ToPtr(any([]any{

				"a", "b", "c",
			})),
			settable: true,
			bindFn: func(binder Binder[any]) {

				_ = binder.Traverse(func(node schema.Schema) error {
					b := node.(BinderAny)
					b.AddConversions(
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					)
					return nil
				})

				binder.AddValidators(
					validator.NewSliceLength[[]any](validator.NewMinimum[int](4, false)),
				)

			},
			error: errors2.NewValidator(
				validator.NewSliceLength[[]any](validator.NewMinimum[int](4, false)),
				[]any{
					"a", "b", "c",
				},
				errors2.NewValidator(
					validator.NewMinimum[int](4, false),
					3,
					nil,
				),
			),

			source: func() container.GetAny {

				result, err := data.NewJsonFromValueDefault([]string{
					"a", "b", "c",
				})
				assert.NoError(t, err)
				return result
			}(),
		},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			t.Parallel()
			binder, ok, err := NewTyped[any]()
			assert.NoError(t, err)
			assert.Equal(t, ok, true)

			err = OptionRecursive(Options(
				OptionTagKey([]string{"json"}),
				OptionConversion(conversion.Json()...),
			))(binder)

			assert.NoError(t, err)

			if testCase.bindFn != nil {
				testCase.bindFn(binder)
			}

			settable := binder.IsSettable(testCase.instance)
			assert.Equal(t, testCase.settable, settable)
			if !settable {
				return
			}

			ok, err = binder.Set(testCase.instance, testCase.source)

			if err != nil {

				assert.Equal(t, testCase.isSet, ok)
				assert.Equal(t, testCase.error, err)

			} else {

				assert.Equal(t, testCase.isSet, ok)
				assert.NoError(t, err)

				assert.Equal(t, testCase.instance, testCase.expect)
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
