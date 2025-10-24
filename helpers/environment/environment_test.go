package environment

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEnvironment_IsValid(t *testing.T) {

	var tt = []struct {
		Name    string
		Value   string
		Valid   bool
		Message string
	}{

		{"Validating 'test' environment", "test", true, "'test' environment should be valid!"},
		{"Validating 'development' environment", "development", true, "'development' environment should be valid!"},
		{"Validating 'production' environment", "prod", true, "'prod' environment should be valid!"},
		{"Validating 'sandbox' environment", "sandbox", true, "'sandbox' environment should be valid!"},
		{"Validating empty environment", "", false, "empty environment should not be valid!"},
		{"Validating incorrect environment", "somethingelse", false, "incorrect environment should not be valid!"},
	}

	for _, tc := range tt {
		testName := tc.Name
		t.Run(testName, func(t *testing.T) {

			if tc.Valid == true {
				assert.True(t, IsValid(tc.Value), tc.Message)
			} else {
				assert.False(t, IsValid(tc.Value), tc.Message)
			}

		})
	}

}

func TestEnvironment_AsString(t *testing.T) {

	var tt = []struct {
		Name        string
		Environment Environment
		Expected    string
	}{

		{"Comparing 'test' environment AsString", Test, "test"},
		{"Comparing 'development' environment AsString", Development, "development"},
		{"Comparing 'prod' environment AsString", Production, "prod"},
		{"Comparing 'sandbox' environment AsString", Sandbox, "sandbox"},
	}

	for _, tc := range tt {
		testName := tc.Name
		t.Run(testName, func(t *testing.T) {
			env := tc.Environment.String()
			assert.Equal(t, env, tc.Expected, fmt.Sprintf("Expecting receive %s. Received: %s", tc.Expected, env))
		})
	}

}

func TestEnvironment_FromString(t *testing.T) {

	var tt = []struct {
		Name     string
		String   string
		Expected Environment
	}{

		{"Converting 'test' to Environment.Test", "test", Test},
		{"Converting 'development' to Environment.Development", "development", Development},
		{"Converting 'prod' to Environment.Production", "prod", Production},
		{"Converting 'sandbox' to Environment.Sandbox", "sandbox", Sandbox},
		{"Converting 'somethingelse' to Environment.Development", "development", Development},
	}

	for _, tc := range tt {
		testName := tc.Name
		t.Run(testName, func(t *testing.T) {
			env := FromString(tc.String)
			assert.Equal(t, env, tc.Expected)
		})
	}

}
