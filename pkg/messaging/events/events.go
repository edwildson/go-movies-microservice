package events

import "encoding/json"

const (
	TypeCreateRequested = "movie.create.requested"
	TypeDeleteRequested = "movie.delete.requested"
)

// Envelope is the broker-agnostic message wrapper.
type Envelope struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

// CreatePayload mirrors the movie create HTTP body.
type CreatePayload struct {
	Title string `json:"title"`
	Year  string `json:"year"`
}

// DeletePayload identifies the movie to soft-delete.
type DeletePayload struct {
	ID int64 `json:"id"`
}

func MarshalEnvelope(eventType string, payload any) ([]byte, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	return json.Marshal(Envelope{Type: eventType, Payload: raw})
}

func UnmarshalEnvelope(data []byte) (Envelope, error) {
	var env Envelope
	err := json.Unmarshal(data, &env)
	return env, err
}
