package model

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEvent(t *testing.T) {
	for _, file := range []string{"event.yaml", "event-span.yaml"} {
		_, err := LoadNote[Event](readSchemas(t).Event, readTestdata(t, file))
		require.NoError(t, err, file)
	}
}

func TestEvent_NoVerses(t *testing.T) {
	event := string(readTestdata(t, "event-span.yaml"))
	without := strings.Replace(event, "verses:", "#", 1)
	require.NotEqual(t, event, without)

	_, err := LoadNote[Event](readSchemas(t).Event, []byte(without))
	require.ErrorContains(t, err, "verses")
}
