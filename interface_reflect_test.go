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
	"github.com/alumigo/schema"
	"github.com/alumigo/sonic/data"
	"github.com/alumigo/validator"
	"github.com/stretchr/testify/assert"
)

func TestInterfaceReflect(t *testing.T) {

	frozenTime := time.Date(2020, time.January, 1, 2, 3, 4, 0, time.UTC)

	t.Parallel()

	testCases := []struct {
		name     string
		error    error
		bindFn   func(p *InterfaceReflect)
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
			bindFn: func(binder *InterfaceReflect) {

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
			bindFn: func(binder *InterfaceReflect) {

				_ = binder.Traverse(func(node schema.Schema) error {
					b := node.(Bind)
					b.AddConversions([]conversion.ConversionAny{
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					})
					return nil
				})
			},
			source: func() container.GetAny {

				bytes, err := json.Marshal(frozenTime.Format(time.RFC3339))
				assert.NoError(t, err)

				result, err := data.NewJson(bytes)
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
			bindFn: func(binder *InterfaceReflect) {

				_ = binder.Traverse(func(node schema.Schema) error {
					b := node.(Bind)
					b.AddConversions([]conversion.ConversionAny{
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					})
					return nil
				})
			},
			error: errors.New("Time.UnmarshalJSON: input is not a JSON string"),
			source: func() container.GetAny {

				bytes, err := json.Marshal([]any{
					frozenTime.Format(time.RFC3339),
				})
				assert.NoError(t, err)

				result, err := data.NewJson(bytes)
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
			bindFn: func(binder *InterfaceReflect) {

				_ = binder.Traverse(func(node schema.Schema) error {
					b := node.(Bind)
					b.AddConversions([]conversion.ConversionAny{
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					})
					return nil
				})
			},
			error: errors.New("Time.UnmarshalJSON: input is not a JSON string"),
			source: func() container.GetAny {

				bytes, err := json.Marshal(struct{}{})
				assert.NoError(t, err)

				result, err := data.NewJson(bytes)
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
			bindFn: func(binder *InterfaceReflect) {

				_ = binder.Traverse(func(node schema.Schema) error {
					b := node.(Bind)
					b.AddConversions([]conversion.ConversionAny{
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					})
					return nil
				})

				binder.AddValidators([]validator.ValidatorAny{
					validator.NewNotNil[time.Time](),
				})
			},
			source: func() container.GetAny {

				bytes, err := json.Marshal(frozenTime.Format(time.RFC3339))
				assert.NoError(t, err)

				result, err := data.NewJson(bytes)
				assert.NoError(t, err)
				return result
			}(),
		},
		{
			name:  "validator invalid",
			isSet: false,
			instance: func() (_ *json.Unmarshaler) {
				var val json.Unmarshaler
				return &val
			}(),
			expect:   &frozenTime,
			settable: true,
			bindFn: func(binder *InterfaceReflect) {

				_ = binder.Traverse(func(node schema.Schema) error {
					b := node.(Bind)
					b.AddConversions([]conversion.ConversionAny{
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					})
					return nil
				})

				binder.AddValidators([]validator.ValidatorAny{
					validator.NewCallback[json.Unmarshaler](func(t json.Unmarshaler) error {

						return errors.New("intentional error")
					}),
				})
				return
			},
			error: errors.New("intentional error"),

			source: func() container.GetAny {

				bytes, err := json.Marshal(frozenTime.Format(time.RFC3339))
				assert.NoError(t, err)

				result, err := data.NewJson(bytes)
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
			bindFn: func(binder *InterfaceReflect) {

				_ = binder.Traverse(func(node schema.Schema) error {
					b := node.(Bind)
					b.AddConversions([]conversion.ConversionAny{
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					})
					b.AddConversions([]conversion.ConversionAny{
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
					})
					return nil
				})
			},
			source: func() container.GetAny {

				bytes, err := json.Marshal(frozenTime.Format(time.RFC3339))
				assert.NoError(t, err)

				result, err := data.NewJson(bytes)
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
				testCase.bindFn(binder.(*InterfaceReflect))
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

			if testCase.error != nil {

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

		})
	}

}
