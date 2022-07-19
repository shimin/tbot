package script_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"gitlab.com/tehidev/tbot/script"
)

func TestRuntim(t *testing.T) {
	run, err := script.LoadRuntime("script_contacts.yml")
	assert.NoError(t, err)

	_ = run
}
