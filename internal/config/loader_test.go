package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewConfigLoader(t *testing.T) {
	loader := NewConfigLoader()
	assert.NotNil(t, loader)
}
