package binder

import (
	"encoding"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/alumigo/container"
	"github.com/alumigo/conversion"
	errors2 "github.com/alumigo/errors"
	"github.com/alumigo/function"
	"github.com/alumigo/schema"
	"github.com/alumigo/sonic/data"
	"github.com/alumigo/validator"
	"github.com/stretchr/testify/assert"
)

type TestMapType map[string]encoding.TextUnmarshaler

func init() {

	RegisterFactory(NewMap[TestMapType, string, encoding.TextUnmarshaler])
}

func TestMap(t *testing.T) {

	frozenTime := time.Date(2020, time.January, 1, 2, 3, 4, 0, time.UTC)

	t.Parallel()

	testCases := []struct {
		name     string
		error    error
		bindFn   func(*Map[TestMapType, string, encoding.TextUnmarshaler])
		instance any
		expect   any
		source   container.GetAny
		isSet    bool
		settable bool
	}{
		{
			name:     "success",
			isSet:    true,
			instance: &TestMapType{},
			expect: &TestMapType{
				"time": &frozenTime,
			},
			settable: true,
			bindFn: func(binder *Map[TestMapType, string, encoding.TextUnmarshaler]) {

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

				bytes, err := json.Marshal(map[string]any{
					"time": frozenTime.Format(time.RFC3339),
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
			instance: &TestMapType{},
			expect:   &TestMapType{},
			settable: true,
			bindFn: func(binder *Map[TestMapType, string, encoding.TextUnmarshaler]) {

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
			instance: &TestMapType{},
			expect:   &TestMapType{},
			settable: true,
			bindFn: func(binder *Map[TestMapType, string, encoding.TextUnmarshaler]) {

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
			instance: TestMapType{},
			settable: false,
		},
		{
			name:     "validator valid",
			isSet:    true,
			instance: &TestMapType{},
			expect: &TestMapType{
				"time": &frozenTime,
			},
			settable: true,
			bindFn: func(binder *Map[TestMapType, string, encoding.TextUnmarshaler]) {

				_ = binder.OptionRecursive(func(node schema.Schema) error {
					b := node.(Bind)
					b.AddConversions([]conversion.ConversionAny{
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					})
					return nil
				})

				binder.AddValidators([]validator.ValidatorAny{
					validator.NewMapLength[TestMapType](validator.NewMinimum[int](1, true)),
				})
			},
			source: func() container.GetAny {

				bytes, err := json.Marshal(map[string]any{
					"time": frozenTime.Format(time.RFC3339),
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
			instance: &TestMapType{},
			expect: &TestMapType{
				"time": &frozenTime,
			},
			settable: true,
			bindFn: func(binder *Map[TestMapType, string, encoding.TextUnmarshaler]) {

				_ = binder.OptionRecursive(func(node schema.Schema) error {
					b := node.(Bind)
					b.AddConversions([]conversion.ConversionAny{
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					})
					return nil
				})

				binder.AddValidators([]validator.ValidatorAny{
					validator.NewMapLength[TestMapType, string, encoding.TextUnmarshaler](validator.NewMinimum[int](2, false)),
				})
			},
			error: errors2.Errors{
				validator.NewErrorValidator(
					validator.NewMapLength[TestMapType, string, encoding.TextUnmarshaler](validator.NewMinimum[int](2, false)),
					TestMapType{
						"time": &frozenTime,
					},
					validator.NewErrorValidator(
						validator.NewMinimum[int](2, false),
						1,
						nil,
					),
				),
			},
			source: func() container.GetAny {

				bytes, err := json.Marshal(map[string]any{
					"time": frozenTime.Format(time.RFC3339),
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
			instance: &TestMapType{},
			expect: &TestMapType{
				"time": &frozenTime,
			},
			settable: true,
			bindFn: func(binder *Map[TestMapType, string, encoding.TextUnmarshaler]) {

				_ = binder.OptionRecursive(func(node schema.Schema) error {
					b := node.(Bind)
					b.AddConversions([]conversion.ConversionAny{
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					})
					b.AddConversions([]conversion.ConversionAny{
						conversion.NewCallback[any, map[string]encoding.TextUnmarshaler](
							func(value any) bool {

								_, ok := value.(string)
								return ok
							},
							func(value any) (map[string]encoding.TextUnmarshaler, bool) {

								{
									result, ok := value.(map[string]encoding.TextUnmarshaler)
									if ok {
										data := map[string]encoding.TextUnmarshaler(result)
										return data, true
									}
								}

								{
									result, ok := value.(map[string]encoding.TextUnmarshaler)
									if ok {
										var data TestMapType
										data = result
										return data, true
									}
								}

								return nil, false
							},
							func(value any, c conversion.CallbackCanConvert) (map[string]encoding.TextUnmarshaler, bool, error) {
								_, ok := value.(string)
								if !ok {
									return map[string]encoding.TextUnmarshaler{}, false, nil
								}

								times := map[string]encoding.TextUnmarshaler{}
								parts := strings.SplitN(value.(string), ":", 2)
								result, err := time.Parse(time.RFC3339, parts[1])
								if err != nil {
									return nil, false, err
								}
								times[parts[0]] = &result

								return times, true, nil
							},
						),
					})
					return nil
				})
			},
			source: func() container.GetAny {

				bytes, err := json.Marshal("time:" + frozenTime.Format(time.RFC3339))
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

			binder, ok, err := AutoFromReflectType(reflect.TypeOf(TestMapType{}))
			assert.NoError(t, err)
			assert.Equal(t, ok, true)

			err = binder.OptionRecursive(
				OptionTagKey([]string{"json"}),
				OptionConversion(conversion.Json()...),
			)
			assert.NoError(t, err)

			if testCase.bindFn != nil {
				testCase.bindFn(binder.(*Map[TestMapType, string, encoding.TextUnmarshaler]))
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
