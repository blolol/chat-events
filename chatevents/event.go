// Package chatevents has Go types for events on the chat:events stream. types.go is generated
// from the schemas by bin/generate-go; this file isn't.
package chatevents

import (
	"encoding/json"
	"errors"
)

// ErrNoType is returned by PeekType for an event without a type.
var ErrNoType = errors.New("chatevents: event has no type")

// PeekType returns an event's type, so a consumer can choose which type to decode the payload
// into, such as Message for "message". Consumers ignore types they don't know.
func PeekType(payload []byte) (string, error) {
	var envelope struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(payload, &envelope); err != nil {
		return "", err
	}
	if envelope.Type == "" {
		return "", ErrNoType
	}
	return envelope.Type, nil
}
