package binder

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/alumigo/container"
	"github.com/alumigo/conversion"
	"github.com/alumigo/http_server/data"
	"github.com/alumigo/schema"

	"github.com/alumigo/validator"
	"github.com/stretchr/testify/assert"
)

var testBasic = func() []byte {

	result, err := json.Marshal(map[string]any{
		"string":         "str",
		"int":            1,
		"bool":           true,
		"uint64":         10,
		"anonString":     "anonString",
		"anonInt":        11,
		"anonBoolean":    true,
		"anonStringPtr":  "anonStringPtr",
		"anonIntPtr":     12,
		"anonBooleanPtr": true,
		"slice": []any{
			"str1",
			"str2",
			"str3",
			"str4",
			"str5",
			"str6",
			"str7",
			"str8",
			"str9",
			"str10",
		},
		"map": map[string]any{
			"A": 1,
			"B": 2,
			"C": 3,
			"D": 4,
			"E": 5,
			"F": 6,
			"G": 7,
			"H": 8,
			"I": 9,
			"J": 10,
		},
		"ptrSubReg": map[string]any{
			"string": "ptrSubReg",
			"int":    1001,
			"bool":   true,
		},
		"ptrSub": map[string]any{
			"string": "ptrSub",
			"int":    1002,
			"bool":   true,
		},
		"sub": map[string]any{
			"string": "sub",
			"int":    1003,
			"bool":   true,
		},
		"subReg": map[string]any{
			"string": "subReg",
			"int":    1004,
			"bool":   true,
		},
		"subs": []map[string]any{
			{
				"string": "subs 1",
				"int":    10,
				"bool":   true,
			},
			{
				"string": "subs 2",
				"int":    20,
				"bool":   true,
			},
		},
		"subMaps": map[string]map[string]any{
			"subMap1": {
				"string": "subs map 1",
				"int":    100,
				"bool":   true,
			},
			"subMap2": {
				"string": "subs map 2",
				"int":    200,
				"bool":   true,
			},
		},
		"any": map[string]int{
			"a": 1,
			"b": 2,
			"c": 3,
			"d": 4,
		},
		"time": "2026-01-21T19:13:15+07:00",
	})

	if err != nil {
		panic(err)
	}

	return result
}()

type TestStructMain struct {
	String string `json:"string"`
	TestStructAnonymouse
	*TestStructAnonymousePtr
	Int       *int                     `json:"int"`
	Uint64    *uint64                  `json:"uint64"`
	Bool      bool                     `json:"bool"`
	Slice     []string                 `json:"slice"`
	Map       map[string]int           `json:"map"`
	PtrSubReg *TestStructSub           `json:"ptrSubReg"`
	PtrSub    *TestStructSub           `json:"ptrSub"`
	SubReg    TestStructSub            `json:"subReg"`
	Sub       TestStructSub            `json:"sub"`
	Subs      []TestStructSub          `json:"subs"`
	SubMaps   map[string]TestStructSub `json:"subMaps"`
	Any       any                      `json:"any"`
	Time      time.Time                `json:"time"`
}
type TestStructSub struct {
	String string `json:"string"`
	Int    int    `json:"int"`
	Bool   bool   `json:"bool"`
}

type TestStructAnonymouse struct {
	AnonString string `json:"anonString"`
	AnonInt    int    `json:"anonInt"`
	AnonBool   bool   `json:"anonBoolean"`
}
type TestStructAnonymousePtr struct {
	AnonStringPtr string `json:"anonStringPtr"`
	AnonIntPtr    int    `json:"anonIntPtr"`
	AnonBoolPtr   bool   `json:"anonBooleanPtr"`
}

func TestStruct(t *testing.T) {

	testCases := []struct {
		name        string
		error       error
		bind        func() BinderAny
		instance    func() any
		source      container.GetAny
		isSet       bool
		expectValue any
	}{

		{
			name:  "success direct",
			isSet: true,
			instance: func() any {
				return &TestStructMain{}
			},
			bind: func() BinderAny {

				str, ok, err := AutoFromType[TestStructMain]()
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				return str

			},
			source: container.NewValue(TestStructMain{
				Int:    new(1),
				Uint64: new(uint64(1)),
			}),
			expectValue: &TestStructMain{
				Int:    new(1),
				Uint64: new(uint64(1)),
			},
		},
		{
			name:  "success json",
			isSet: true,
			instance: func() any {
				return &TestStructMain{}
			},
			bind: func() BinderAny {

				Node, ok := schema.NewStruct(reflect.TypeOf(TestStructMain{}))
				assert.Equal(t, ok, true)

				str, ok, err := AutoFromSchema(Node, OptionRecursive(OptionTagKey([]string{"json"})))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				err = str.Traverse(OptionConversion(conversion.Json()...))
				assert.NoError(t, err)

				return str

			},
			source: func() container.GetAny {
				result, err := data.NewJsonDefault(testBasic)
				assert.NoError(t, err)
				return result
			}(),
			expectValue: func() *TestStructMain {
				instanceJson := &TestStructMain{}
				assert.NoError(t, json.Unmarshal(testBasic, instanceJson))
				return instanceJson
			}(),
		},
		{
			name:  "validated valid",
			isSet: true,
			instance: func() any {
				return &TestStructMain{}
			},
			bind: func() BinderAny {

				Node, ok := schema.NewStruct(reflect.TypeOf(TestStructMain{}))
				assert.Equal(t, ok, true)

				str, ok, err := AutoFromSchema(Node, OptionRecursive(OptionTagKey([]string{"json"})))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				err = str.Traverse(OptionConversion(conversion.Json()...))
				assert.NoError(t, err)

				err = str.Traverse(OptionValidator(validator.NewCallback(func(t TestStructMain) error {
					return validator.NewMinimum[int](1, true).Validate(*t.Int)

				})))
				assert.NoError(t, err)

				return str

			},
			source: func() container.GetAny {
				result, err := data.NewJsonDefault(testBasic)
				assert.NoError(t, err)
				return result
			}(),
			expectValue: func() *TestStructMain {
				instanceJson := &TestStructMain{}
				assert.NoError(t, json.Unmarshal(testBasic, instanceJson))
				return instanceJson
			}(),
		},
		{
			name:  "validated invalid",
			isSet: true,
			instance: func() any {
				return &TestStructMain{}
			},
			bind: func() BinderAny {

				Node, ok := schema.NewStruct(reflect.TypeOf(TestStructMain{}))
				assert.Equal(t, ok, true)

				str, ok, err := AutoFromSchema(Node, OptionRecursive(OptionTagKey([]string{"json"})))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				err = str.Traverse(OptionConversion(conversion.Json()...))
				assert.NoError(t, err)

				err = str.Traverse(OptionValidator(validator.NewCallback(func(t TestStructMain) error {
					return validator.NewMinimum[int](1, false).Validate(*t.Int)

				})))
				assert.NoError(t, err)

				return str

			},
			source: func() container.GetAny {
				result, err := data.NewJsonDefault(testBasic)
				assert.NoError(t, err)
				return result
			}(),
			error: validator.NewMinimum[int](1, false).Validate(1),
			expectValue: func() *TestStructMain {
				instanceJson := &TestStructMain{}
				assert.NoError(t, json.Unmarshal(testBasic, instanceJson))
				return instanceJson
			}(),
		},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			t.Parallel()

			target := testCase.instance()
			b := testCase.bind()
			ok, err := b.SetAny(target, testCase.source)

			if err != nil {

				assert.Equal(t, testCase.isSet, ok)
				assert.Equal(t, testCase.error, err)

			} else {

				assert.Equal(t, testCase.isSet, ok)
				assert.NoError(t, err)

				assert.Equal(t, testCase.expectValue, target)
			}

			if err == nil {

				err = b.ValidateAny(reflect.ValueOf(target).Elem().Interface())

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

func TestStructTyped(t *testing.T) {

	t.Parallel()

	testCases := []struct {
		name        string
		error       error
		bind        func() Binder[TestStructMain]
		instance    func() *TestStructMain
		source      container.GetAny
		isSet       bool
		expectValue any
	}{

		{
			name:  "validated valid",
			isSet: true,
			instance: func() *TestStructMain {
				return &TestStructMain{}
			},
			bind: func() Binder[TestStructMain] {

				str, ok, err := NewTyped[TestStructMain](OptionRecursive(OptionTagKey([]string{"json"})))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				err = str.Traverse(OptionConversion(conversion.Json()...))
				assert.NoError(t, err)

				err = str.Traverse(OptionValidator(validator.NewCallback(func(t TestStructMain) error {
					return validator.NewMinimum[int](1, true).Validate(*t.Int)

				})))
				assert.NoError(t, err)

				return str

			},
			source: func() container.GetAny {
				result, err := data.NewJsonDefault(testBasic)
				assert.NoError(t, err)
				return result
			}(),
			expectValue: func() *TestStructMain {
				instanceJson := &TestStructMain{}
				assert.NoError(t, json.Unmarshal(testBasic, instanceJson))
				return instanceJson
			}(),
		},
		{
			name:  "validated invalid",
			isSet: true,
			instance: func() *TestStructMain {
				return &TestStructMain{}
			},
			bind: func() Binder[TestStructMain] {

				str, ok, err := NewTyped[TestStructMain](OptionRecursive(OptionTagKey([]string{"json"})))
				assert.NoError(t, err)
				assert.Equal(t, ok, true)

				err = str.Traverse(OptionConversion(conversion.Json()...))
				assert.NoError(t, err)

				err = str.Traverse(OptionValidator(validator.NewCallback(func(t TestStructMain) error {
					return validator.NewMinimum[int](1, false).Validate(*t.Int)

				})))
				assert.NoError(t, err)

				return str

			},
			source: func() container.GetAny {
				result, err := data.NewJsonDefault(testBasic)
				assert.NoError(t, err)
				return result
			}(),
			error: validator.NewMinimum[int](1, false).Validate(1),
			expectValue: func() *TestStructMain {
				instanceJson := &TestStructMain{}
				assert.NoError(t, json.Unmarshal(testBasic, instanceJson))
				return instanceJson
			}(),
		},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			t.Parallel()

			target := testCase.instance()
			b := testCase.bind()
			ok, err := b.Set(target, testCase.source)

			if err != nil {

				assert.Equal(t, testCase.isSet, ok)
				assert.Equal(t, testCase.error, err)

			} else {

				assert.Equal(t, testCase.isSet, ok)
				assert.NoError(t, err)

				assert.Equal(t, testCase.expectValue, target)
			}

			if err == nil {

				err = b.Validate(*target)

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

func TestStructReflectRealMapAnyFailed(t *testing.T) {

	t.Parallel()

	type PaymentCreate struct {
		Info map[string]any `body:"info"`
	}

	str, ok, err := AutoFromType[PaymentCreate]()
	assert.NoError(t, err)
	assert.Equal(t, ok, true)
	assert.NotNil(t, str)

	str.Traverse(OptionEmbeddedConversionStructField)
	str.Traverse(OptionEmbeddedStructField)
	str.Traverse(OptionEmbeddedValidator)
	str.Traverse(OptionEmbeddedValidatorStructField)
	str.Traverse(OptionEmbeddedConversion)
	str.Traverse(OptionEmbeddedConversionStructField)

}
