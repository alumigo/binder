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

type TestSliceType []encoding.TextUnmarshaler

func init() {

	RegisterFactory(NewSlice[TestSliceType, encoding.TextUnmarshaler])
	RegisterFactory(NewInterface[encoding.TextUnmarshaler])
}

func TestSlice(t *testing.T) {

	frozenTime := time.Date(2020, time.January, 1, 2, 3, 4, 0, time.UTC)

	t.Parallel()

	testCases := []struct {
		name     string
		error    error
		bindFn   func(*Slice[TestSliceType, encoding.TextUnmarshaler])
		instance any
		expect   any
		source   container.GetAny
		isSet    bool
		settable bool
	}{
		{
			name:     "success",
			isSet:    true,
			instance: &TestSliceType{},
			expect: &TestSliceType{
				&frozenTime,
			},
			settable: true,
			bindFn: func(binder *Slice[TestSliceType, encoding.TextUnmarshaler]) {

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
			instance: &TestSliceType{},
			expect:   &TestSliceType{},
			settable: true,
			bindFn: func(binder *Slice[TestSliceType, encoding.TextUnmarshaler]) {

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
			name:     "not settable",
			isSet:    true,
			instance: TestSliceType{},
			settable: false,
		},
		{
			name:     "validator valid",
			isSet:    true,
			instance: &TestSliceType{},
			expect: &TestSliceType{
				&frozenTime,
			},
			settable: true,
			bindFn: func(binder *Slice[TestSliceType, encoding.TextUnmarshaler]) {

				_ = binder.OptionRecursive(func(node schema.Schema) error {
					b := node.(Bind)
					b.AddConversions([]conversion.ConversionAny{
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					})
					return nil
				})

				binder.AddValidators([]validator.ValidatorAny{
					validator.NewSliceLength[TestSliceType](validator.NewMinimum[int](1, true)),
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
			instance: &TestSliceType{},
			expect: &TestSliceType{
				&frozenTime,
			},
			settable: true,
			bindFn: func(binder *Slice[TestSliceType, encoding.TextUnmarshaler]) {

				_ = binder.OptionRecursive(func(node schema.Schema) error {
					b := node.(Bind)
					b.AddConversions([]conversion.ConversionAny{
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					})
					return nil
				})

				binder.AddValidators([]validator.ValidatorAny{
					validator.NewSliceLength[[]encoding.TextUnmarshaler](validator.NewMinimum[int](2, false)),
				})

				assert.Equal(t, 1, len(binder.Validator))

			},
			error: errors2.Errors{
				validator.NewErrorValidator(
					validator.NewSliceLength[[]encoding.TextUnmarshaler](validator.NewMinimum[int](2, false)),
					[]encoding.TextUnmarshaler{
						&frozenTime,
					},
					validator.NewErrorValidator(
						validator.NewMinimum[int](2, false),
						1,
						nil,
					),
				),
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
			name:     "converted",
			isSet:    true,
			instance: &TestSliceType{},
			expect: &TestSliceType{
				&frozenTime,
			},
			settable: true,
			bindFn: func(binder *Slice[TestSliceType, encoding.TextUnmarshaler]) {

				_ = binder.OptionRecursive(func(node schema.Schema) error {
					b := node.(Bind)
					b.AddConversions([]conversion.ConversionAny{
						conversion.NewPointerDereference[any, time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
						conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
					})
					b.AddConversions([]conversion.ConversionAny{
						conversion.NewCallback[any, []encoding.TextUnmarshaler](
							func(value any) bool {

								_, ok := value.(string)
								return ok
							},
							nil,
							func(value any, c conversion.CallbackCanConvert) ([]encoding.TextUnmarshaler, bool, error) {
								_, ok := value.(string)
								if !ok {
									return []encoding.TextUnmarshaler{}, false, nil
								}

								times := []encoding.TextUnmarshaler{}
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

			binder, ok, err := AutoFromReflectType(reflect.TypeOf(TestSliceType{}))
			assert.NoError(t, err)
			assert.Equal(t, ok, true)

			err = binder.OptionRecursive(
				OptionTagKey([]string{"json"}),
				OptionConversion(conversion.Json()...),
			)
			assert.NoError(t, err)

			if testCase.bindFn != nil {
				testCase.bindFn(binder.(*Slice[TestSliceType, encoding.TextUnmarshaler]))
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
