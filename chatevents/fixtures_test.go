package chatevents

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

// roundTrip decodes a payload into the generated type for its event type, then encodes it again.
func roundTrip(payload []byte) ([]byte, error) {
	eventType, err := PeekType(payload)
	if err != nil {
		return nil, err
	}

	switch eventType {
	case "message":
		return decodeAndEncode(payload, UnmarshalMessage)
	case "join":
		return decodeAndEncode(payload, UnmarshalJoin)
	case "leave":
		return decodeAndEncode(payload, UnmarshalLeave)
	case "nick":
		return decodeAndEncode(payload, UnmarshalNick)
	case "topic":
		return decodeAndEncode(payload, UnmarshalTopic)
	case "edit":
		return decodeAndEncode(payload, UnmarshalEdit)
	case "delete":
		return decodeAndEncode(payload, UnmarshalDelete)
	case "reaction":
		return decodeAndEncode(payload, UnmarshalReaction)
	case "minecraft:advancement":
		return decodeAndEncode(payload, UnmarshalMinecraftAdvancement)
	case "minecraft:death":
		return decodeAndEncode(payload, UnmarshalMinecraftDeath)
	case "minecraft:server:started", "minecraft:server:stopping", "minecraft:server:stopped":
		return decodeAndEncode(payload, UnmarshalMinecraftServer)
	case "wheaties:invocation":
		return decodeAndEncode(payload, UnmarshalWheatiesInvocation)
	case "bridge:gateways:update":
		return decodeAndEncode(payload, UnmarshalBridgeGatewaysUpdate)
	default:
		return nil, fmt.Errorf("no Go type for event type %q", eventType)
	}
}

func decodeAndEncode[T any](payload []byte, unmarshal func([]byte) (T, error)) ([]byte, error) {
	event, err := unmarshal(payload)
	if err != nil {
		return nil, fmt.Errorf("decoding: %w", err)
	}
	return json.Marshal(event)
}

// normalizeTimestamps rewrites every "timestamp" so that equal instants compare equal: Go encodes
// 23:40:01.180Z as 23:40:01.18Z.
func normalizeTimestamps(value any) any {
	switch v := value.(type) {
	case map[string]any:
		for key, child := range v {
			if s, ok := child.(string); ok && key == "timestamp" {
				if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
					v[key] = t.UTC().Format(time.RFC3339Nano)
					continue
				}
			}
			v[key] = normalizeTimestamps(child)
		}
	case []any:
		for i, child := range v {
			v[i] = normalizeTimestamps(child)
		}
	}
	return value
}

func decodeGeneric(t *testing.T, data []byte) any {
	t.Helper()
	var value any
	if err := json.Unmarshal(data, &value); err != nil {
		t.Fatal(err)
	}
	return normalizeTimestamps(value)
}

// Every valid fixture decodes into its event type's Go type, and encoding it again gives back the
// same JSON, so the generated types cover every field the fixtures use.
func TestValidFixturesRoundTrip(t *testing.T) {
	paths, err := filepath.Glob("../fixtures/valid/*.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) == 0 {
		t.Fatal("no fixtures found")
	}

	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			payload, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}

			encoded, err := roundTrip(payload)
			if err != nil {
				t.Fatal(err)
			}

			if want, got := decodeGeneric(t, payload), decodeGeneric(t, encoded); !reflect.DeepEqual(want, got) {
				t.Errorf("round trip changed the event\nwant: %s\n got: %s", payload, encoded)
			}
		})
	}
}

func TestPeekType(t *testing.T) {
	eventType, err := PeekType([]byte(`{"version": 1, "type": "wheaties:invocation"}`))
	if err != nil || eventType != "wheaties:invocation" {
		t.Errorf("PeekType = %q, %v", eventType, err)
	}

	if _, err := PeekType([]byte(`{"version": 1}`)); err != ErrNoType {
		t.Errorf("PeekType without a type: err = %v, want ErrNoType", err)
	}
}
