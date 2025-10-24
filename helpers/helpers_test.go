package helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewUUID(t *testing.T) {
	uuid1 := NewUUID()
	uuid2 := NewUUID()

	assert.NotEqual(t, uuid1, uuid2)
	assert.NotEqual(t, uuid1.String(), "")
	assert.NotEqual(t, uuid2.String(), "")
}

func TestNewUUIDString(t *testing.T) {
	uuidStr1 := NewUUIDString()
	uuidStr2 := NewUUIDString()

	assert.NotEqual(t, uuidStr1, uuidStr2)
	assert.NotEqual(t, uuidStr1, "")
	assert.NotEqual(t, uuidStr2, "")
}

func TestUUIDFromString(t *testing.T) {
	strUUID := "d318b87c-241a-4e5f-859e-f90128eae734"

	assert.Equal(t, strUUID, UUIDFromString(strUUID).String())
}
