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
	"github.com/alumigo/http_server/data"
	"github.com/alumigo/schema"

	"github.com/alumigo/validator"
	errors2 "github.com/alumigo/validator/errors"
	"github.com/stretchr/testify/assert"
)

type TestSliceReflectStruct []json.Unmarshaler

func TestSliceReflect(t *testing.T) {

	frozenTime := time.Date(2020, time.January, 1, 2, 3, 4, 0, time.UTC)

	t.Parallel()

	testCases := []struct {
		name     string
		error    error
		bindFn   func(*Slice)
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
			bindFn: func(binder *Slice) {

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
			instance: &TestSliceReflectStruct{},
			expect:   &TestSliceReflectStruct{},
			settable: true,
			bindFn: func(binder *Slice) {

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
			instance: &TestSliceReflectStruct{},
			expect:   &TestSliceReflectStruct{},
			settable: true,
			bindFn: func(binder *Slice) {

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
			bindFn: func(binder *Slice) {

				_ = binder.Traverse(func(node schema.Schema) error {
					b := node.(BinderAny)
					b.AddConversions(
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					)
					return nil
				})

				binder.AddValidators(
					validator.NewSliceLength[[]json.Unmarshaler](validator.NewMinimum[int](1, false)),
				)
				assert.Equal(t, 1, len(binder.Validator))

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
			instance: &TestSliceReflectStruct{},
			expect: &TestSliceReflectStruct{
				&frozenTime,
			},
			settable: true,
			bindFn: func(binder *Slice) {

				_ = binder.Traverse(func(node schema.Schema) error {
					b := node.(BinderAny)
					b.AddConversions(
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					)
					return nil
				})

				binder.AddValidators(
					validator.NewSliceLength[TestSliceReflectStruct](validator.NewMinimum[int](2, false)),
				)
				assert.Equal(t, 1, len(binder.Validator))

			},
			error: errors2.NewValidator(
				validator.NewSliceLength[TestSliceReflectStruct](validator.NewMinimum[int](2, false)),
				TestSliceReflectStruct{
					&frozenTime,
				},
				errors2.NewValidator(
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

				result, err := data.NewJsonDefault(bytes)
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
			bindFn: func(binder *Slice) {

				_ = binder.Traverse(func(node schema.Schema) error {
					b := node.(BinderAny)
					b.AddConversions(
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					)
					b.AddConversions(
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

			binder, ok, err := AutoFromReflection(reflect.TypeOf(TestSliceReflectStruct{}))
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
				testCase.bindFn(binder.(*Slice))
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

func TestSliceTyped(t *testing.T) {

	frozenTime := time.Date(2020, time.January, 1, 2, 3, 4, 0, time.UTC)

	t.Parallel()

	testCases := []struct {
		name     string
		error    error
		bindFn   func(binder Binder[TestSliceReflectStruct])
		instance *TestSliceReflectStruct
		expect   *TestSliceReflectStruct
		source   container.GetAny
		isSet    bool
		settable bool
	}{

		{
			name:     "validator valid",
			isSet:    true,
			instance: &TestSliceReflectStruct{},
			expect: &TestSliceReflectStruct{
				&frozenTime,
			},
			settable: true,
			bindFn: func(bnd Binder[TestSliceReflectStruct]) {

				_ = bnd.Traverse(func(node schema.Schema) error {
					b := node.(BinderAny)
					b.AddConversions(
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					)
					return nil
				})

				bnd.AddValidators(
					validator.NewSliceLength[[]json.Unmarshaler](validator.NewMinimum[int](1, false)),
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
			instance: &TestSliceReflectStruct{},
			expect: &TestSliceReflectStruct{
				&frozenTime,
			},
			settable: true,
			bindFn: func(binder Binder[TestSliceReflectStruct]) {

				_ = binder.Traverse(func(node schema.Schema) error {
					b := node.(BinderAny)
					b.AddConversions(
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					)
					return nil
				})

				binder.AddValidators(
					validator.NewSliceLength[TestSliceReflectStruct](validator.NewMinimum[int](2, false)),
				)

			},
			error: errors2.NewValidator(
				validator.NewSliceLength[TestSliceReflectStruct](validator.NewMinimum[int](2, false)),
				TestSliceReflectStruct{
					&frozenTime,
				},
				errors2.NewValidator(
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

				result, err := data.NewJsonDefault(bytes)
				assert.NoError(t, err)
				return result
			}(),
		},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			t.Parallel()

			binder, ok, err := NewTyped[TestSliceReflectStruct]()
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
