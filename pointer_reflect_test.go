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
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

func TestPointerReflect(t *testing.T) {

	frozenTime := time.Date(2020, time.January, 1, 2, 3, 4, 0, time.UTC)

	t.Parallel()

	testCases := []struct {
		name     string
		error    error
		bind     *PointerReflect
		instance any
		expect   any
		source   container.GetAny
		isSet    bool
		settable bool
	}{
		{
			name:     "success interface",
			isSet:    true,
			instance: lo.ToPtr(new(json.Unmarshaler)),
			expect:   &frozenTime,
			settable: true,
			bind: func() *PointerReflect {

				binder, ok, err := AutoFromReflection(reflect.TypeOf(new(json.Unmarshaler)))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				_ = binder.Traverse(func(node schema.Schema) error {
					b := node.(Bind)
					b.AddConversions([]conversion.ConversionAny{
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					})
					return nil
				})

				return binder.(*PointerReflect)
			}(),
			source: func() container.GetAny {

				bytes, err := json.Marshal(frozenTime.Format(time.RFC3339))
				assert.NoError(t, err)

				result, err := data.NewJson(bytes)
				assert.NoError(t, err)
				return result
			}(),
		},
		{
			name: "success primitive",
			bind: func() *PointerReflect {

				s, ok := schema.NewPointer(reflect.TypeOf(lo.ToPtr(true)))
				assert.Equal(t, ok, true)
				binder, ok, err := NewPointerReflect(s)
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				return binder.(*PointerReflect)
			}(),
			isSet:    true,
			instance: lo.ToPtr(lo.ToPtr(true)),
			expect:   (true),
			settable: true,
			source:   container.NewValue[any]((true)),
		},
		{
			name:     "empty",
			isSet:    false,
			instance: lo.ToPtr(new(json.Unmarshaler)),
			expect:   nil,
			settable: true,
			bind: func() *PointerReflect {

				binder, ok, err := AutoFromReflection(reflect.TypeOf(new(json.Unmarshaler)))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				_ = binder.Traverse(func(node schema.Schema) error {
					b := node.(Bind)
					b.AddConversions([]conversion.ConversionAny{
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					})
					return nil
				})

				return binder.(*PointerReflect)
			}(),
		},
		{
			name: "nil",
			bind: func() *PointerReflect {

				s, ok := schema.NewPointer(reflect.TypeOf(lo.ToPtr(true)))
				assert.Equal(t, ok, true)
				binder, ok, err := NewPointerReflect(s)
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				return binder.(*PointerReflect)
			}(),
			isSet:    false,
			instance: lo.ToPtr(lo.ToPtr(true)),
			expect:   (true),
			settable: true,
			source:   container.NewValue[any]((nil)),
		},
		{
			name: "not settable",
			bind: func() *PointerReflect {

				binder, ok, err := AutoFromReflection(reflect.TypeOf(new(json.Unmarshaler)))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				return binder.(*PointerReflect)
			}(),
			isSet:    true,
			instance: new(json.Unmarshaler),
			settable: false,
		},
		{
			name:     "validator valid",
			isSet:    true,
			instance: lo.ToPtr(new(json.Unmarshaler)),
			expect:   &frozenTime,
			settable: true,
			bind: func() *PointerReflect {

				binder, ok, err := AutoFromReflection(reflect.TypeOf(new(json.Unmarshaler)))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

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
				return binder.(*PointerReflect)
			}(),
			source: func() container.GetAny {

				bytes, err := json.Marshal(frozenTime.Format(time.RFC3339))
				assert.NoError(t, err)

				result, err := data.NewJson(bytes)
				assert.NoError(t, err)
				return result
			}(),
		},
		{
			name:     "validator invalid",
			isSet:    false,
			instance: lo.ToPtr(new(json.Unmarshaler)),
			expect:   &frozenTime,
			settable: true,
			bind: func() *PointerReflect {

				binder, ok, err := AutoFromReflection(reflect.TypeOf(new(json.Unmarshaler)))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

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
				return binder.(*PointerReflect)
			}(),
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
			name:     "converted",
			isSet:    true,
			instance: lo.ToPtr(new(json.Unmarshaler)),
			expect:   &frozenTime,
			settable: true,
			bind: func() *PointerReflect {

				binder, ok, err := AutoFromReflection(reflect.TypeOf(new(json.Unmarshaler)))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				_ = binder.Traverse(func(node schema.Schema) error {
					b := node.(Bind)
					b.AddConversions([]conversion.ConversionAny{
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					})
					b.AddConversions([]conversion.ConversionAny{
						conversion.NewCallback[any, *json.Unmarshaler](
							func(value any) bool {

								_, ok := value.(string)
								return ok
							},
							nil,
							func(value any, c conversion.CallbackCanConvert) (*json.Unmarshaler, bool, error) {
								data, ok := value.(string)
								if !ok {
									return nil, false, nil
								}

								result, err := time.Parse(time.RFC3339, data)
								if err != nil {
									return nil, false, err
								}

								var iface json.Unmarshaler
								iface = &result

								return &iface, true, nil
							},
						),
					})
					return nil
				})
				return binder.(*PointerReflect)
			}(),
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

			//binder, ok, err := AutoFromReflection(reflect.TypeOf(new(json.Unmarshaler)))
			//assert.NoError(t, err)
			//assert.Equal(t, ok, true)

			binder := testCase.bind

			err := binder.Traverse(
				Options(
					OptionTagKey([]string{"json"}),
					OptionConversion(conversion.Json()...),
				),
			)
			assert.NoError(t, err)

			//if testCase.bindFn != nil {
			//	testCase.bindFn(binder.(*PointerReflect))
			//}

			settable := binder.IsSettable(testCase.instance)
			assert.Equal(t, testCase.settable, settable)
			if !settable {
				return
			}

			ok := false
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

				instance := reflect.ValueOf(testCase.instance).Elem().Elem().Interface()

				assert.Equal(t, testCase.expect, instance)
			}

		})
	}

}
