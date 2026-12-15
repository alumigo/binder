package binder

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/alumigo/container"
	"github.com/alumigo/conversion"
	"github.com/alumigo/function"
	"github.com/alumigo/http_server/data"
	"github.com/alumigo/schema"
	"github.com/samber/lo"

	"github.com/alumigo/validator"
	"github.com/stretchr/testify/assert"
)

func TestInterfaceReflect(t *testing.T) {

	frozenTime := time.Date(2020, time.January, 1, 2, 3, 4, 0, time.UTC)

	t.Parallel()

	testCases := []struct {
		name     string
		error    error
		bindFn   func(p *Interface)
		instance any
		expect   any
		source   container.GetAny
		isSet    bool
		settable bool
	}{
		{
			name:  "direct",
			isSet: true,
			instance: func() *json.Unmarshaler {
				var val json.Unmarshaler
				return &val
			}(),
			expect:   &frozenTime,
			settable: true,
			bindFn: func(binder *Interface) {

			},
			source: func() container.GetAny {

				return container.NewValue(&frozenTime)
			}(),
		},
		{
			name:  "json",
			isSet: true,
			instance: func() (_ *json.Unmarshaler) {
				var val json.Unmarshaler
				return &val
			}(),
			expect:   &frozenTime,
			settable: true,
			bindFn: func(binder *Interface) {

				_ = binder.Traverse(func(node schema.Schema) error {
					b := node.(BinderAny)
					b.AddConversions(
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					)
					return nil
				})
			},
			source: func() container.GetAny {

				bytes, err := json.Marshal(frozenTime.Format(time.RFC3339))
				assert.NoError(t, err)

				result, err := data.NewJsonDefault(bytes)
				assert.NoError(t, err)
				return result
			}(),
		},
		{
			name:  "invalid json",
			isSet: false,
			instance: func() (_ *json.Unmarshaler) {
				var val json.Unmarshaler
				return &val
			}(),

			settable: true,
			bindFn: func(binder *Interface) {

				_ = binder.Traverse(func(node schema.Schema) error {
					b := node.(BinderAny)
					b.AddConversions(
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					)
					return nil
				})
			},
			error: errors.New("Time.UnmarshalJSON: input is not a JSON string"),
			source: func() container.GetAny {

				bytes, err := json.Marshal([]any{
					frozenTime.Format(time.RFC3339),
				})
				assert.NoError(t, err)

				result, err := data.NewJsonDefault(bytes)
				assert.NoError(t, err)
				return result
			}(),
		},
		{
			name:  "empty",
			isSet: false,
			instance: func() (_ *json.Unmarshaler) {
				var val json.Unmarshaler
				return &val
			}(),
			settable: true,
			bindFn: func(binder *Interface) {

				_ = binder.Traverse(func(node schema.Schema) error {
					b := node.(BinderAny)
					b.AddConversions(
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					)
					return nil
				})
			},
			error: errors.New("Time.UnmarshalJSON: input is not a JSON string"),
			source: func() container.GetAny {

				bytes, err := json.Marshal(struct{}{})
				assert.NoError(t, err)

				result, err := data.NewJsonDefault(bytes)
				assert.NoError(t, err)
				return result
			}(),
		},
		{
			name:  "not settable",
			isSet: true,
			instance: func() (_ json.Unmarshaler) {
				var val json.Unmarshaler
				return val
			}(),
			settable: false,
		},
		{
			name:  "validator valid",
			isSet: true,
			instance: func() (_ *json.Unmarshaler) {
				var val json.Unmarshaler
				return &val
			}(),
			expect:   &frozenTime,
			settable: true,
			bindFn: func(binder *Interface) {

				_ = binder.Traverse(func(node schema.Schema) error {
					b := node.(BinderAny)
					b.AddConversions(
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					)
					return nil
				})

				binder.AddValidators(
					validator.NewNotNil[time.Time](),
				)
			},
			source: func() container.GetAny {

				bytes, err := json.Marshal(frozenTime.Format(time.RFC3339))
				assert.NoError(t, err)

				result, err := data.NewJsonDefault(bytes)
				assert.NoError(t, err)
				return result
			}(),
		},
		{
			name:  "validator invalid",
			isSet: true,
			instance: func() (_ *json.Unmarshaler) {
				var val json.Unmarshaler
				return &val
			}(),
			expect:   &frozenTime,
			settable: true,
			bindFn: func(binder *Interface) {

				_ = binder.Traverse(func(node schema.Schema) error {
					b := node.(BinderAny)
					b.AddConversions(
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					)
					return nil
				})

				binder.AddValidators(
					validator.NewCallback[json.Unmarshaler](func(t json.Unmarshaler) error {
						return errors.New("intentional error")
					}),
				)
				return
			},
			error: errors.New("intentional error"),

			source: func() container.GetAny {

				bytes, err := json.Marshal(frozenTime.Format(time.RFC3339))
				assert.NoError(t, err)

				result, err := data.NewJsonDefault(bytes)
				assert.NoError(t, err)
				return result
			}(),
		},
		{
			name:  "converted",
			isSet: true,
			instance: func() (_ *json.Unmarshaler) {
				var val json.Unmarshaler
				return &val
			}(),
			expect:   &frozenTime,
			settable: true,
			bindFn: func(binder *Interface) {

				_ = binder.Traverse(func(node schema.Schema) error {
					b := node.(BinderAny)
					b.AddConversions(
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					)
					b.AddConversions(
						conversion.NewCallback[any, json.Unmarshaler](
							func(value any) bool {

								_, ok := value.(string)
								return ok
							},
							nil,
							func(value any, c conversion.CallbackCanConvert) (json.Unmarshaler, bool, error) {
								str, ok := value.(string)
								if !ok {
									return nil, false, nil
								}

								times, err := time.Parse(time.RFC3339, str)
								if err != nil {
									return nil, false, err
								}

								return &times, true, nil
							},
						),
					)
					return nil
				})
			},
			source: func() container.GetAny {

				bytes, err := json.Marshal(frozenTime.Format(time.RFC3339))
				assert.NoError(t, err)

				result, err := data.NewJsonDefault(bytes)
				assert.NoError(t, err)
				return result
			}(),
		},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			t.Parallel()

			var val *json.Unmarshaler
			binder, ok, err := AutoFromReflection(reflect.TypeOf(val).Elem())
			assert.NoError(t, err)
			assert.Equal(t, ok, true)

			err = binder.Traverse(
				Options(
					OptionTagKey([]string{"json"}),
					OptionConversion(conversion.Json()...),
				),
			)
			assert.NoError(t, err)

			if testCase.bindFn != nil {
				testCase.bindFn(binder.(*Interface))
			}

			settable := binder.IsSettable(testCase.instance)
			assert.Equal(t, testCase.settable, settable)
			if !settable {
				return
			}

			ok = false
			if testCase.source != nil {
				ok, err = binder.SetAny(testCase.instance, testCase.source)
			} else {
				err = binder.ValidateAny(testCase.instance)
			}

			if err != nil {

				assert.Equal(t, testCase.isSet, ok)
				assert.Equal(t, testCase.error, err)

			} else {

				assert.Equal(t, testCase.isSet, ok)
				assert.NoError(t, err)

				assert.Equal(t,
					testCase.expect,
					reflect.ValueOf(testCase.instance).Elem().Interface(),
				)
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

func TestInterfaceType(t *testing.T) {

	frozenTime := time.Date(2020, time.January, 1, 2, 3, 4, 0, time.UTC)

	t.Parallel()

	testCases := []struct {
		name     string
		error    error
		bindFn   func(p Binder[json.Unmarshaler])
		instance *json.Unmarshaler
		expect   *json.Unmarshaler
		source   container.GetAny
		isSet    bool
		settable bool
	}{
		{
			name:  "validator valid",
			isSet: true,
			instance: func() (_ *json.Unmarshaler) {
				var val json.Unmarshaler
				return &val
			}(),
			expect:   lo.ToPtr(json.Unmarshaler(&frozenTime)),
			settable: true,
			bindFn: func(binder Binder[json.Unmarshaler]) {

				_ = binder.Traverse(func(node schema.Schema) error {
					b := node.(BinderAny)
					b.AddConversions(
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					)
					return nil
				})

				binder.AddValidators(
					validator.NewNotNil[time.Time](),
				)
			},
			source: func() container.GetAny {

				bytes, err := json.Marshal(frozenTime.Format(time.RFC3339))
				assert.NoError(t, err)

				result, err := data.NewJsonDefault(bytes)
				assert.NoError(t, err)
				return result
			}(),
		},
		{
			name:  "validator invalid",
			isSet: true,
			instance: func() (_ *json.Unmarshaler) {
				var val json.Unmarshaler
				return &val
			}(),
			expect:   lo.ToPtr(json.Unmarshaler(&frozenTime)),
			settable: true,
			bindFn: func(binder Binder[json.Unmarshaler]) {

				_ = binder.Traverse(func(node schema.Schema) error {
					b := node.(BinderAny)
					b.AddConversions(
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					)
					return nil
				})

				binder.AddValidators(
					validator.NewCallback[json.Unmarshaler](func(t json.Unmarshaler) error {
						return errors.New("intentional error")
					}),
				)
				return
			},
			error: errors.New("intentional error"),

			source: func() container.GetAny {

				bytes, err := json.Marshal(frozenTime.Format(time.RFC3339))
				assert.NoError(t, err)

				result, err := data.NewJsonDefault(bytes)
				assert.NoError(t, err)
				return result
			}(),
		},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			t.Parallel()

			binder, ok, err := NewTyped[json.Unmarshaler]()
			assert.NoError(t, err)
			assert.Equal(t, ok, true)

			err = binder.Traverse(
				Options(
					OptionTagKey([]string{"json"}),
					OptionConversion(conversion.Json()...),
				),
			)
			assert.NoError(t, err)

			if testCase.bindFn != nil {
				testCase.bindFn(binder)
			}

			settable := binder.IsSettable(testCase.instance)
			assert.Equal(t, testCase.settable, settable)
			if !settable {
				return
			}

			ok = false
			if testCase.source != nil {
				ok, err = binder.SetAny(testCase.instance, testCase.source)
			} else {
				err = binder.ValidateAny(testCase.instance)
			}

			if err != nil {

				assert.Equal(t, testCase.isSet, ok)
				assert.Equal(t, testCase.error, err)

			} else {

				assert.Equal(t, testCase.isSet, ok)
				assert.NoError(t, err)

				assert.Equal(t,
					*testCase.expect,
					*testCase.instance,
				)
			}

			if err == nil {

				err = binder.ValidateAny(*testCase.instance)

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
