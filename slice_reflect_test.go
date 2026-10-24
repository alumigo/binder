package binder

import (
	"encoding/json"
	"reflect"
	"strings"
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

type TestSliceReflectStruct []json.Unmarshaler

func TestSliceReflect(t *testing.T) {

	frozenTime := time.Date(2020, time.January, 1, 2, 3, 4, 0, time.UTC)

	t.Parallel()

	testCases := []struct {
		name     string
		error    error
		bindFn   func(*SliceReflect)
		instance any
		expect   any
		source   container.GetAny
		isSet    bool
		settable bool
	}{
		{
			name:     "success",
			isSet:    true,
			instance: &TestSliceReflectStruct{},
			expect: &TestSliceReflectStruct{
				&frozenTime,
			},
			settable: true,
			bindFn: func(binder *SliceReflect) {

				_ = binder.OptionRecursive(func(node schema.Schema) error {
					b := node.(Bind)
					b.AddConversions([]conversion.ConversionAny{
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					})
					return nil
				})
			},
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
			name:     "invalid json",
			isSet:    false,
			instance: &TestSliceReflectStruct{},
			expect:   &TestSliceReflectStruct{},
			settable: true,
			bindFn: func(binder *SliceReflect) {

				_ = binder.OptionRecursive(func(node schema.Schema) error {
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
			name:     "empty",
			isSet:    false,
			instance: &TestSliceReflectStruct{},
			expect:   &TestSliceReflectStruct{},
			settable: true,
			bindFn: func(binder *SliceReflect) {

				_ = binder.OptionRecursive(func(node schema.Schema) error {
					b := node.(Bind)
					b.AddConversions([]conversion.ConversionAny{
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					})
					return nil
				})
			},
			source: func() container.GetAny {

				bytes, err := json.Marshal([]any{})
				assert.NoError(t, err)

				result, err := data.NewJson(bytes)
				assert.NoError(t, err)
				return result
			}(),
		},
		{
			name:     "not settable",
			isSet:    true,
			instance: TestSliceReflectStruct{},
			settable: false,
		},
		{
			name:     "validator valid",
			isSet:    true,
			instance: &TestSliceReflectStruct{},
			expect: &TestSliceReflectStruct{
				&frozenTime,
			},
			settable: true,
			bindFn: func(binder *SliceReflect) {

				_ = binder.OptionRecursive(func(node schema.Schema) error {
					b := node.(Bind)
					b.AddConversions([]conversion.ConversionAny{
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					})
					return nil
				})

				binder.AddValidators([]validator.ValidatorAny{
					validator.NewSliceLength[[]json.Unmarshaler](validator.NewMinimum[int](1, false)),
				})
				assert.Equal(t, 1, len(binder.Validator))

			},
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
			name:     "validator invalid",
			isSet:    false,
			instance: &TestSliceReflectStruct{},
			expect: &TestSliceReflectStruct{
				&frozenTime,
			},
			settable: true,
			bindFn: func(binder *SliceReflect) {

				_ = binder.OptionRecursive(func(node schema.Schema) error {
					b := node.(Bind)
					b.AddConversions([]conversion.ConversionAny{
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					})
					return nil
				})

				binder.AddValidators([]validator.ValidatorAny{
					validator.NewSliceLength[TestSliceReflectStruct](validator.NewMinimum[int](2, false)),
				})
				assert.Equal(t, 1, len(binder.Validator))

			},
			error: validator.NewErrorValidator(
				validator.NewSliceLength[TestSliceReflectStruct](validator.NewMinimum[int](2, false)),
				TestSliceReflectStruct{
					&frozenTime,
				},
				validator.NewErrorValidator(
					validator.NewMinimum[int](2, false),
					1,
					nil,
				),
			),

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
			instance: &TestSliceReflectStruct{},
			expect: &TestSliceReflectStruct{
				&frozenTime,
			},
			settable: true,
			bindFn: func(binder *SliceReflect) {

				_ = binder.OptionRecursive(func(node schema.Schema) error {
					b := node.(Bind)
					b.AddConversions([]conversion.ConversionAny{
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					})
					b.AddConversions([]conversion.ConversionAny{
						conversion.NewCallback[any, TestSliceReflectStruct](
							func(value any) bool {

								_, ok := value.(string)
								return ok
							},
							nil,
							func(value any, c conversion.CallbackCanConvert) (TestSliceReflectStruct, bool, error) {
								_, ok := value.(string)
								if !ok {
									return TestSliceReflectStruct{}, false, nil
								}

								times := TestSliceReflectStruct{}
								for _, part := range strings.Split(value.(string), ",") {
									result, err := time.Parse(time.RFC3339, part)
									if err != nil {
										return nil, false, err
									}
									times = append(times, &result)
								}

								return times, true, nil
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

			binder, ok, err := AutoFromReflectType(reflect.TypeOf(TestSliceReflectStruct{}))
			assert.NoError(t, err)
			assert.Equal(t, ok, true)

			err = binder.OptionRecursive(
				OptionTagKey([]string{"json"}),
				OptionConversion(conversion.Json()...),
			)
			assert.NoError(t, err)

			if testCase.bindFn != nil {
				testCase.bindFn(binder.(*SliceReflect))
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

				assert.Equal(t, testCase.instance, testCase.expect)
			}

		})
	}

}
