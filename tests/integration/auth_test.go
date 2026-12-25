package integration

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/alive1258/restaurant-management-api/pkg/password"
)

func TestPasswordHashAndCompare(t *testing.T) {
	h, err := password.Hash("secret1234")
	assert.NoError(t, err)
	assert.NotEqual(t, "secret1234", h)
	assert.True(t, password.Compare(h, "secret1234"))
	assert.False(t, password.Compare(h, "wrong"))
}