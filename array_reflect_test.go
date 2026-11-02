package binder

import (
	"encoding/json"
	"errors"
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

type TestArrayReflectStruct [5]json.Unmarshaler

func TestArrayReflect(t *testing.T) {

	frozenTime := time.Date(2020, time.January, 1, 2, 3, 4, 0, time.UTC)

	t.Parallel()

	testCases := []struct {
		name     string
		error    error
		bindFn   func(*ArrayReflect)
		instance any
		expect   any
		source   container.GetAny
		isSet    bool
		settable bool
	}{
		{
			name:     "direct",
			isSet:    true,
			instance: &TestArrayReflectStruct{},
			expect: &TestArrayReflectStruct{
				&frozenTime,
				&frozenTime,
				&frozenTime,
				&frozenTime,
				&frozenTime,
			},
			settable: true,
			bindFn: func(binder *ArrayReflect) {

				_ = binder.Traverse(func(node schema.Schema) error {
					return nil
				})
			},
			source: func() container.GetAny {

				return container.NewValue(TestArrayReflectStruct{
					&frozenTime,
					&frozenTime,
					&frozenTime,
					&frozenTime,
					&frozenTime,
				})
			}(),
		},
		{
			name:     "json",
			isSet:    true,
			instance: &TestArrayReflectStruct{},
			expect: &TestArrayReflectStruct{
				&frozenTime,
			},
			settable: true,
			bindFn: func(binder *ArrayReflect) {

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
			instance: &TestArrayReflectStruct{},
			expect:   &TestArrayReflectStruct{
				//&frozenTime,
			},
			settable: true,
			bindFn: func(binder *ArrayReflect) {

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
			name:     "empty",
			isSet:    false,
			instance: &TestArrayReflectStruct{},
			expect:   &TestArrayReflectStruct{},
			settable: true,
			bindFn: func(binder *ArrayReflect) {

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
			instance: TestArrayReflectStruct{},
			settable: false,
		},
		{
			name:     "validator valid",
			isSet:    true,
			instance: &TestArrayReflectStruct{},
			expect: &TestArrayReflectStruct{
				&frozenTime,
			},
			settable: true,
			bindFn: func(binder *ArrayReflect) {

				_ = binder.Traverse(func(node schema.Schema) error {
					b := node.(Bind)
					b.AddConversions([]conversion.ConversionAny{
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					})
					return nil
				})

				binder.AddValidators([]validator.ValidatorAny{
					validator.NewCallback[TestArrayReflectStruct]( /*"validator",*/ func(validator TestArrayReflectStruct) error {
						return nil
					}),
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
			name:     "validator invalid",
			isSet:    false,
			instance: &TestArrayReflectStruct{},
			expect: &TestArrayReflectStruct{
				&frozenTime,
			},
			settable: true,
			bindFn: func(binder *ArrayReflect) {

				_ = binder.Traverse(func(node schema.Schema) error {
					b := node.(Bind)
					b.AddConversions([]conversion.ConversionAny{
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					})
					return nil
				})

				binder.AddValidators([]validator.ValidatorAny{
					validator.NewCallback[TestArrayReflectStruct](func(validator TestArrayReflectStruct) error {
						return errors.New("intentional error")

					}),
				})
			},
			error: errors.New("intentional error"),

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
			instance: &TestArrayReflectStruct{},
			expect: &TestArrayReflectStruct{
				&frozenTime,
			},
			settable: true,
			bindFn: func(binder *ArrayReflect) {

				_ = binder.Traverse(func(node schema.Schema) error {
					b := node.(Bind)
					b.AddConversions([]conversion.ConversionAny{
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					})
					b.AddConversions([]conversion.ConversionAny{
						conversion.NewCallback[any, TestArrayReflectStruct](
							func(value any) bool {

								_, ok := value.(string)
								return ok
							},
							nil,
							func(value any, c conversion.CallbackCanConvert) (TestArrayReflectStruct, bool, error) {
								_, ok := value.(string)
								if !ok {
									return TestArrayReflectStruct{}, false, nil
								}

								times := TestArrayReflectStruct{}
								for i, part := range strings.Split(value.(string), ",") {
									result, err := time.Parse(time.RFC3339, part)
									if err != nil {
										return TestArrayReflectStruct{}, false, err
									}
									times[i] = &result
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

			binder, ok, err := AutoFromReflection(reflect.TypeOf(TestArrayReflectStruct{}))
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
				testCase.bindFn(binder.(*ArrayReflect))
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
