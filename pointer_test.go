package binder

import (
	"encoding/json"
	"errors"
	"reflect"
	"strconv"
	"testing"
	"time"

	"github.com/alumigo/container"
	"github.com/alumigo/conversion"
	"github.com/alumigo/function"
	"github.com/alumigo/http_server/data"
	"github.com/alumigo/schema"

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
		bind     *Pointer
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
			bind: func() *Pointer {

				binder, ok, err := AutoFromReflection(reflect.TypeOf(new(json.Unmarshaler)))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				_ = binder.Traverse(func(node schema.Schema) error {
					b := node.(BinderAny)
					b.AddConversions(
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					)
					return nil
				})

				return binder.(*Pointer)
			}(),
			source: func() container.GetAny {

				bytes, err := json.Marshal(frozenTime.Format(time.RFC3339))
				assert.NoError(t, err)

				result, err := data.NewJsonDefault(bytes)
				assert.NoError(t, err)
				return result
			}(),
		},
		{
			name: "success primitive",
			bind: func() *Pointer {

				s, ok := schema.NewPointer(reflect.TypeOf(lo.ToPtr(true)))
				assert.Equal(t, ok, true)
				binder, ok, err := NewPointer(s)
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				return binder.(*Pointer)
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
			bind: func() *Pointer {

				binder, ok, err := AutoFromReflection(reflect.TypeOf(new(json.Unmarshaler)))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				_ = binder.Traverse(func(node schema.Schema) error {
					b := node.(BinderAny)
					b.AddConversions(
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					)
					return nil
				})

				return binder.(*Pointer)
			}(),
		},
		{
			name: "nil",
			bind: func() *Pointer {

				s, ok := schema.NewPointer(reflect.TypeOf(lo.ToPtr(true)))
				assert.Equal(t, ok, true)
				binder, ok, err := NewPointer(s)
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				return binder.(*Pointer)
			}(),
			isSet:    false,
			instance: lo.ToPtr(lo.ToPtr(true)),
			expect:   (true),
			settable: true,
			source:   container.NewValue[any]((nil)),
		},
		{
			name: "not settable",
			bind: func() *Pointer {

				binder, ok, err := AutoFromReflection(reflect.TypeOf(new(json.Unmarshaler)))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				return binder.(*Pointer)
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
			bind: func() *Pointer {

				binder, ok, err := AutoFromReflection(reflect.TypeOf(new(json.Unmarshaler)))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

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
				return binder.(*Pointer)
			}(),
			source: func() container.GetAny {

				bytes, err := json.Marshal(frozenTime.Format(time.RFC3339))
				assert.NoError(t, err)

				result, err := data.NewJsonDefault(bytes)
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
			bind: func() *Pointer {

				binder, ok, err := AutoFromReflection(reflect.TypeOf(new(json.Unmarshaler)))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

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
				return binder.(*Pointer)
			}(),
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
			name:     "converted",
			isSet:    true,
			instance: lo.ToPtr(new(json.Unmarshaler)),
			expect:   &frozenTime,
			settable: true,
			bind: func() *Pointer {

				binder, ok, err := AutoFromReflection(reflect.TypeOf(new(json.Unmarshaler)))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				_ = binder.Traverse(func(node schema.Schema) error {
					b := node.(BinderAny)
					b.AddConversions(
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					)
					b.AddConversions(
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
					)
					return nil
				})
				return binder.(*Pointer)
			}(),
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

			binder := testCase.bind

			err := binder.Traverse(
				Options(
					OptionTagKey([]string{"json"}),
					OptionConversion(conversion.Json()...),
				),
			)
			assert.NoError(t, err)

			settable := binder.IsSettable(testCase.instance)
			assert.Equal(t, testCase.settable, settable)
			if !settable {
				return
			}

			ok := false
			if testCase.source != nil {
				ok, err = binder.SetAny(testCase.instance, testCase.source)
			}

			if err != nil {

				assert.Equal(t, testCase.isSet, ok)
				assert.Equal(t, testCase.error, err)

			} else {

				assert.Equal(t, testCase.isSet, ok)
				assert.NoError(t, err)

				instance := reflect.ValueOf(testCase.instance).Elem().Elem().Interface()

				assert.Equal(t, testCase.expect, instance)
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

func TestPointerTyped(t *testing.T) {

	frozenTime := lo.ToPtr(time.Date(2020, time.January, 1, 2, 3, 4, 0, time.UTC))

	t.Parallel()

	testCases := []struct {
		name     string
		error    error
		bind     Binder[*json.Unmarshaler]
		instance **json.Unmarshaler
		expect   *json.Unmarshaler
		source   container.GetAny
		isSet    bool
		settable bool
	}{
		{
			name:     "validator valid",
			isSet:    true,
			instance: lo.ToPtr(new(json.Unmarshaler)),
			expect:   lo.ToPtr(json.Unmarshaler(frozenTime)),
			settable: true,
			bind: func() Binder[*json.Unmarshaler] {

				binder, ok, err := NewTyped[*json.Unmarshaler]()
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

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
				return binder
			}(),
			source: func() container.GetAny {

				bytes, err := json.Marshal(frozenTime.Format(time.RFC3339))
				assert.NoError(t, err)

				result, err := data.NewJsonDefault(bytes)
				assert.NoError(t, err)
				return result
			}(),
		},
		{
			name:     "validator invalid",
			isSet:    false,
			instance: lo.ToPtr(new(json.Unmarshaler)),
			expect:   lo.ToPtr(json.Unmarshaler(frozenTime)),
			settable: true,
			bind: func() Binder[*json.Unmarshaler] {

				binder, ok, err := NewTyped[*json.Unmarshaler]()
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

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
				return binder
			}(),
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
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			t.Parallel()

			binder := testCase.bind

			err := binder.Traverse(
				Options(
					OptionTagKey([]string{"json"}),
					OptionConversion(conversion.Json()...),
				),
			)
			assert.NoError(t, err)

			settable := binder.IsSettable(testCase.instance)
			assert.Equal(t, testCase.settable, settable)
			if !settable {
				return
			}

			ok := false
			if testCase.source != nil {
				ok, err = binder.SetAny(testCase.instance, testCase.source)
			}

			if err != nil {

				assert.Equal(t, testCase.isSet, ok)
				assert.Equal(t, testCase.error, err)

			} else {

				assert.Equal(t, testCase.isSet, ok)
				assert.NoError(t, err)

				assert.Equal(t, testCase.expect, *testCase.instance)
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

func TestPointerConverted(t *testing.T) {

	binder, ok, err := NewTyped[*string]()
	assert.NoError(t, err)
	assert.Equal(t, ok, true)

	_ = binder.Traverse(func(node schema.Schema) error {
		b := node.(BinderAny)
		b.AddConversions(
			conversion.NewCallback[any, *string](
				func(value any) bool {

					_, ok := value.(int)
					return ok
				},
				nil,
				func(value any, c conversion.CallbackCanConvert) (*string, bool, error) {
					i, ok := value.(int)
					if !ok {
						return nil, false, nil
					}

					iface := strconv.Itoa(i)

					return &iface, true, nil
				},
			),
		)
		return nil
	})

	target := new("")
	ok, err = binder.Set(&target, container.NewValue(100))
	assert.True(t, ok)
	assert.NoError(t, err)
	assert.Equal(t, "100", *target)

}
