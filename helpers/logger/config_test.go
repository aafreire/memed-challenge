package logger

import (
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"

	"memed/helpers/environment"
)

func TestConfig(t *testing.T) {
	out := Config("", environment.Test)
	assert.NotNil(t, out)
	assert.IsType(t, &zerolog.Logger{}, out)
}
