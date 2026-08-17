package events_test

import (
	"encoding/json"
	"testing"

	"github.com/edwildson/go-movies-microservice/pkg/messaging/events"
)

func TestMarshalUnmarshalCreate(t *testing.T) {
	t.Parallel()

	body, err := events.MarshalEnvelope(events.TypeCreateRequested, events.CreatePayload{
		Title: "Inception",
		Year:  "2010",
	})
	if err != nil {
		t.Fatal(err)
	}

	env, err := events.UnmarshalEnvelope(body)
	if err != nil {
		t.Fatal(err)
	}
	if env.Type != events.TypeCreateRequested {
		t.Fatalf("type = %s", env.Type)
	}

	var payload events.CreatePayload
	if err := json.Unmarshal(env.Payload, &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Title != "Inception" || payload.Year != "2010" {
		t.Fatalf("payload = %#v", payload)
	}
}
