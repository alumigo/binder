package binder

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
)

type TestStringSuper string

const TestStringSuperA = "A"

type TestStructWithSuper struct {
	String TestStringSuper
}

func TestAutoSuper(t *testing.T) {

	t.Parallel()

	testCases := []struct {
		name         string
		argument     reflect.Type
		expectOk     bool
		expectError  error
		expectSchema BinderAny
	}{
		{
			name:        "string",
			argument:    reflect.TypeOf(TestStringSuperA),
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "struct",
			argument:    reflect.TypeOf(TestStructWithSuper{}),
			expectOk:    true,
			expectError: nil,
		},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			t.Parallel()

			Sc, ok, err := AutoFromReflection(testCase.argument)
			assert.Equal(t, testCase.expectOk, ok)
			assert.Equal(t, testCase.expectError, err)
			assert.NotNil(t, Sc)

		})
	}
}
