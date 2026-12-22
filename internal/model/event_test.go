package model

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEvent(t *testing.T) {
	for _, file := range []string{"event.yaml", "event-span.yaml"} {
		_, err := loadNote[Event](readSchemas(t).Event.Head, readTestdata(t, file))
		require.NoError(t, err, file)
	}
}
