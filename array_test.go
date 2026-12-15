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
	"github.com/alumigo/http_server/data"
	"github.com/alumigo/schema"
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
		bindFn   func(*Array)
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
			bindFn: func(binder *Array) {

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
			bindFn: func(binder *Array) {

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
			name:     "invalid json",
			isSet:    false,
			instance: &TestArrayReflectStruct{},
			expect:   &TestArrayReflectStruct{},
			settable: true,
			bindFn: func(binder *Array) {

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
			name:     "empty",
			isSet:    false,
			instance: &TestArrayReflectStruct{},
			expect:   &TestArrayReflectStruct{},
			settable: true,
			bindFn: func(binder *Array) {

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

				bytes, err := json.Marshal([]any{})
				assert.NoError(t, err)

				result, err := data.NewJsonDefault(bytes)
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
			bindFn: func(binder *Array) {

				_ = binder.Traverse(func(node schema.Schema) error {
					b := node.(BinderAny)
					b.AddConversions(
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					)
					return nil
				})

				binder.AddValidators(
					validator.NewCallback[TestArrayReflectStruct]( /*"validator",*/ func(validator TestArrayReflectStruct) error {
						return nil
					}),
				)
			},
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
			name:     "validator invalid",
			isSet:    true,
			instance: &TestArrayReflectStruct{},
			expect: &TestArrayReflectStruct{
				&frozenTime,
			},
			settable: true,
			bindFn: func(binder *Array) {

				_ = binder.Traverse(func(node schema.Schema) error {
					b := node.(BinderAny)
					b.AddConversions(
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					)
					return nil
				})

				binder.AddValidators(
					validator.NewCallback[TestArrayReflectStruct](func(validator TestArrayReflectStruct) error {
						return errors.New("intentional error")

					}),
				)
			},
			error: errors.New("intentional error"),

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
			instance: &TestArrayReflectStruct{},
			expect: &TestArrayReflectStruct{
				&frozenTime,
			},
			settable: true,
			bindFn: func(binder *Array) {

				_ = binder.Traverse(func(node schema.Schema) error {
					b := node.(BinderAny)
					b.AddConversions(
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					)
					b.AddConversions(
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
				testCase.bindFn(binder.(*Array))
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

				assert.Equal(t, testCase.instance, testCase.expect)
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

func TestArrayType(t *testing.T) {

	frozenTime := time.Date(2020, time.January, 1, 2, 3, 4, 0, time.UTC)

	t.Parallel()

	testCases := []struct {
		name     string
		error    error
		bindFn   func(Binder[TestArrayReflectStruct])
		instance *TestArrayReflectStruct
		expect   *TestArrayReflectStruct
		source   container.GetAny
		isSet    bool
		settable bool
	}{
		{
			name:     "validator valid",
			isSet:    true,
			instance: &TestArrayReflectStruct{},
			expect: &TestArrayReflectStruct{
				&frozenTime,
			},
			settable: true,
			bindFn: func(binder Binder[TestArrayReflectStruct]) {

				_ = binder.Traverse(func(node schema.Schema) error {
					b := node.(BinderAny)
					b.AddConversions(
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					)
					return nil
				})

				binder.AddValidators(
					validator.NewCallback[TestArrayReflectStruct]( /*"validator",*/ func(validator TestArrayReflectStruct) error {
						return nil
					}),
				)
			},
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
			name:     "validator invalid",
			isSet:    true,
			instance: &TestArrayReflectStruct{},
			expect: &TestArrayReflectStruct{
				&frozenTime,
			},
			settable: true,
			bindFn: func(binder Binder[TestArrayReflectStruct]) {

				_ = binder.Traverse(func(node schema.Schema) error {
					b := node.(BinderAny)
					b.AddConversions(
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					)
					return nil
				})

				binder.AddValidators(
					validator.NewCallback[TestArrayReflectStruct](func(validator TestArrayReflectStruct) error {
						return errors.New("intentional error")

					}),
				)
			},
			error: errors.New("intentional error"),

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

			binder, ok, err := NewTyped[TestArrayReflectStruct]()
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
