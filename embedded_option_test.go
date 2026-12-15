package binder

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/alumigo/binder/addressable"
	"github.com/alumigo/conversion"
	"github.com/alumigo/http_server/data"
	"github.com/alumigo/schema"

	"github.com/stretchr/testify/assert"
)

type TestOptionStruct struct {
	Slice []string `json:"slice"`
}

func (this *TestOptionStruct) EmbeddedOption(any) ([]addressable.Option, error) {

	return []addressable.Option{
		addressable.NewOption(this,
			OptionConversion(
				conversion.NewCallback[any, TestOptionStruct](
					func(value any) bool {
						_, ok := value.(string)
						return ok
					},
					nil,
					func(value any, c conversion.CallbackCanConvert) (result TestOptionStruct, ok bool, err error) {

						var str string
						str, ok = value.(string)
						if ok {
							return TestOptionStruct{
								Slice: strings.Split(str, ","),
							}, ok, nil
						}
						return
					},
				),
			),
		),
	}, nil
}

func TestOption(t *testing.T) {

	t.Parallel()

	var bind BinderAny

	{
		iface := TestOptionStruct{}
		Node, ok := schema.NewAuto(reflect.TypeOf(iface))
		assert.Equal(t, ok, true)

		var err error
		bind, ok, err = AutoFromSchema(Node, OptionTagKey([]string{"json"}))
		assert.NoError(t, err)
		assert.Equal(t, ok, true)

		err = bind.Traverse(func(bind schema.Schema) error {

			b, ok := bind.(BinderAny)
			if ok {
				b.AddConversions(conversion.Json()...)
			}
			return nil
		})
		assert.NoError(t, err)

		err = OptionEmbedded(bind)
		assert.NoError(t, err)
	}

	testCases := []struct {
		name   string
		error  error
		expect *TestOptionStruct
		source any
		isSet  bool
	}{
		{
			name:  "valid slice",
			isSet: true,
			expect: &TestOptionStruct{
				Slice: []string{"a", "b", "c"},
			},
			source: map[string]any{
				"slice": []string{"a", "b", "c"},
			},
		},
		{
			name:  "valid string",
			isSet: true,
			expect: &TestOptionStruct{
				Slice: []string{"a", "b", "c"},
			},
			source: "a,b,c",
		},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			t.Parallel()

			bytes, err := json.Marshal(testCase.source)
			assert.NoError(t, err)

			source, err := data.NewJsonDefault(bytes)
			assert.NoError(t, err)

			target := &TestOptionStruct{}

			ok, err := bind.SetAny(target, source)

			assert.Equal(t, testCase.isSet, ok)

			if err != nil {

				assert.Equal(t, testCase.error, err)

			} else {

				assert.NoError(t, err)

				assert.Equal(t, target, testCase.expect)
			}

		})
	}

}
