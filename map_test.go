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

type TestMapReflectType map[string]json.Unmarshaler

func TestMapReflect(t *testing.T) {

	frozenTime := time.Date(2020, time.January, 1, 2, 3, 4, 0, time.UTC)

	t.Parallel()

	testCases := []struct {
		name     string
		error    error
		bindFn   func() *Map
		instance any
		expect   any
		source   container.GetAny
		isSet    bool
		settable bool
	}{
		{
			name:     "success typed",
			isSet:    true,
			instance: &TestMapReflectType{},
			expect: &TestMapReflectType{
				"time": &frozenTime,
			},
			settable: true,
			bindFn: func() *Map {

				binder, ok, err := AutoFromReflection(reflect.TypeOf(TestMapReflectType{}))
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

				return binder.(*Map)
			},
			source: func() container.GetAny {

				bytes, err := json.Marshal(map[string]any{
					"time": frozenTime.Format(time.RFC3339),
				})
				assert.NoError(t, err)

				result, err := data.NewJsonDefault(bytes)
				assert.NoError(t, err)
				return result
			}(),
		},
		{
			name:     "success any",
			isSet:    true,
			instance: &map[string]any{},
			expect: &map[string]any{
				"int": 1,
			},
			settable: true,
			bindFn: func() *Map {

				binder, ok, err := AutoFromReflection(reflect.TypeOf(map[string]any{}))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				return binder.(*Map)

			},
			source: func() container.GetAny {

				return container.NewMap(map[string]any{
					"int": container.NewValue(1),
				})
			}(),
		},
		{
			name:     "invalid json",
			isSet:    false,
			instance: &TestMapReflectType{},
			expect:   &TestMapReflectType{},
			settable: true,
			bindFn: func() *Map {

				binder, ok, err := AutoFromReflection(reflect.TypeOf(TestMapReflectType{}))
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

				return binder.(*Map)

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
			instance: &TestMapReflectType{},
			expect:   &TestMapReflectType{},
			settable: true,
			bindFn: func() *Map {

				binder, ok, err := AutoFromReflection(reflect.TypeOf(TestMapReflectType{}))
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
				return binder.(*Map)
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
			instance: TestMapReflectType{},
			settable: false,
			bindFn: func() *Map {
				binder, ok, err := AutoFromReflection(reflect.TypeOf(TestMapReflectType{}))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				return binder.(*Map)
			},
		},
		{
			name:     "validator valid",
			isSet:    true,
			instance: &TestMapReflectType{},
			expect: &TestMapReflectType{
				"time": &frozenTime,
			},
			settable: true,
			bindFn: func() *Map {

				binder, ok, err := AutoFromReflection(reflect.TypeOf(TestMapReflectType{}))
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
					validator.NewMapLength[TestMapReflectType](validator.NewMinimum[int](1, true)),
				)

				return binder.(*Map)
			},
			source: func() container.GetAny {

				bytes, err := json.Marshal(map[string]any{
					"time": frozenTime.Format(time.RFC3339),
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
			instance: &TestMapReflectType{},
			expect: &TestMapReflectType{
				"time": &frozenTime,
			},
			settable: true,
			bindFn: func() *Map {

				binder, ok, err := AutoFromReflection(reflect.TypeOf(TestMapReflectType{}))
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
					validator.NewMapLength[TestMapReflectType, string, json.Unmarshaler](validator.NewMinimum[int](2, false)),
				)

				return binder.(*Map)
			},
			error: errors2.NewValidator(
				validator.NewMapLength[TestMapReflectType, string, json.Unmarshaler](validator.NewMinimum[int](2, false)),
				TestMapReflectType{
					"time": &frozenTime,
				},

				errors2.NewValidator(
					validator.NewMinimum[int](2, false),
					1,
					nil,
				),
			),

			source: func() container.GetAny {

				bytes, err := json.Marshal(map[string]any{
					"time": frozenTime.Format(time.RFC3339),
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
			instance: &TestMapReflectType{},
			expect: &TestMapReflectType{
				"time": &frozenTime,
			},
			settable: true,
			bindFn: func() *Map {

				binder, ok, err := AutoFromReflection(reflect.TypeOf(TestMapReflectType{}))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				_ = binder.Traverse(func(node schema.Schema) error {
					b := node.(BinderAny)
					b.AddConversions(
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					)
					b.AddConversions(
						conversion.NewCallback[any, TestMapReflectType](
							func(value any) bool {

								_, ok := value.(string)
								return ok
							},
							func(value any) (TestMapReflectType, bool) {

								{
									result, ok := value.(TestMapReflectType)
									if ok {
										data := map[string]json.Unmarshaler(result)
										return data, true
									}
								}

								{
									result, ok := value.(map[string]json.Unmarshaler)
									if ok {
										var data TestMapReflectType
										data = result
										return data, true
									}
								}

								return nil, false
							},
							func(value any, c conversion.CallbackCanConvert) (TestMapReflectType, bool, error) {
								_, ok := value.(string)
								if !ok {
									return TestMapReflectType{}, false, nil
								}

								times := TestMapReflectType{}
								parts := strings.SplitN(value.(string), ":", 2)
								result, err := time.Parse(time.RFC3339, parts[1])
								if err != nil {
									return nil, false, err
								}
								times[parts[0]] = &result

								return times, true, nil
							},
						),
					)
					return nil
				})

				return binder.(*Map)
			},
			source: func() container.GetAny {

				bytes, err := json.Marshal("time:" + frozenTime.Format(time.RFC3339))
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

			binder := testCase.bindFn()

			settable := binder.IsSettable(testCase.instance)
			assert.Equal(t, testCase.settable, settable)
			if !settable {
				return
			}

			ok, err := binder.SetAny(testCase.instance, testCase.source)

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

func TestMapTyped(t *testing.T) {

	frozenTime := time.Date(2020, time.January, 1, 2, 3, 4, 0, time.UTC)

	t.Parallel()

	testCases := []struct {
		name     string
		error    error
		bindFn   func() Binder[TestMapReflectType]
		instance *TestMapReflectType
		expect   *TestMapReflectType
		source   container.GetAny
		isSet    bool
		settable bool
	}{
		{
			name:     "validator valid",
			isSet:    true,
			instance: &TestMapReflectType{},
			expect: &TestMapReflectType{
				"time": &frozenTime,
			},
			settable: true,
			bindFn: func() Binder[TestMapReflectType] {

				binder, ok, err := NewTyped[TestMapReflectType]()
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
					validator.NewMapLength[TestMapReflectType](validator.NewMinimum[int](1, true)),
				)

				return binder
			},
			source: func() container.GetAny {

				bytes, err := json.Marshal(map[string]any{
					"time": frozenTime.Format(time.RFC3339),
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
			instance: &TestMapReflectType{},
			expect: &TestMapReflectType{
				"time": &frozenTime,
			},
			settable: true,
			bindFn: func() Binder[TestMapReflectType] {

				binder, ok, err := NewTyped[TestMapReflectType]()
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
					validator.NewMapLength[TestMapReflectType, string, json.Unmarshaler](validator.NewMinimum[int](2, false)),
				)

				return binder
			},
			error: errors2.NewValidator(
				validator.NewMapLength[TestMapReflectType, string, json.Unmarshaler](validator.NewMinimum[int](2, false)),
				TestMapReflectType{
					"time": &frozenTime,
				},

				errors2.NewValidator(
					validator.NewMinimum[int](2, false),
					1,
					nil,
				),
			),

			source: func() container.GetAny {

				bytes, err := json.Marshal(map[string]any{
					"time": frozenTime.Format(time.RFC3339),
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

			binder := testCase.bindFn()

			settable := binder.IsSettable(testCase.instance)
			assert.Equal(t, testCase.settable, settable)
			if !settable {
				return
			}

			ok, err := binder.Set(testCase.instance, testCase.source)

			if err != nil {

				assert.Equal(t, testCase.isSet, ok)
				assert.Equal(t, testCase.error, err)

			} else {

				assert.Equal(t, testCase.isSet, ok)
				assert.NoError(t, err)

				assert.Equal(t, testCase.instance, testCase.expect)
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
