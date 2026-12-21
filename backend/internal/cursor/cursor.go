// Opaque cursor envelopes let the server change its internal ID scheme without breaking clients.
// v1 and bare IDs remain supported for cursors persisted by older clients.
package cursor

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"strings"

	"github.com/rotisserie/eris"
)

const (
	v1Prefix = "v1:"
	v2Prefix = "v2:"
)

// OrderBy and Direction must remain stable independently of repository column names.
type Payload struct {
	ID          string
	HasOrdering bool
	OrderBy     string
	Direction   string
	OrderKey    string
}

// Short JSON keys keep the base64 payload small across every edge cursor.
// Pointers distinguish missing or null fields from legal empty strings, avoiding incorrect page boundaries.
type v2Body struct {
	ID        *string `json:"i"`
	OrderBy   *string `json:"o"`
	Direction *string `json:"d"`
	OrderKey  *string `json:"k"`
}

// Mutable ordering keys need EncodeV2 to avoid duplicate or skipped rows when the boundary row is edited.
func Encode(id string) string {
	return v1Prefix + base64.RawURLEncoding.EncodeToString([]byte(id))
}

func EncodeV2(p Payload) string {
	body, err := json.Marshal(v2Body{
		ID:        &p.ID,
		OrderBy:   &p.OrderBy,
		Direction: &p.Direction,
		OrderKey:  &p.OrderKey,
	})
	if err != nil {
		// Falling back to v1 keeps pagination working, at the cost of edit sensitivity.
		return Encode(p.ID)
	}
	return v2Prefix + base64.RawURLEncoding.EncodeToString(body)
}

func Decode(c string) (Payload, error) {
	switch {
	case strings.HasPrefix(c, v2Prefix):
		raw, err := base64.RawURLEncoding.DecodeString(c[len(v2Prefix):])
		if err != nil {
			return Payload{}, eris.Wrap(err, "cursor: invalid v2 base64 payload")
		}
		body, err := decodeV2Body(raw)
		if err != nil {
			return Payload{}, err
		}
		return Payload{
			ID:          *body.ID,
			HasOrdering: true,
			OrderBy:     *body.OrderBy,
			Direction:   *body.Direction,
			OrderKey:    *body.OrderKey,
		}, nil
	case strings.HasPrefix(c, v1Prefix):
		decoded, err := base64.RawURLEncoding.DecodeString(c[len(v1Prefix):])
		if err != nil {
			return Payload{}, eris.Wrap(err, "cursor: invalid v1 base64 payload")
		}
		return Payload{ID: string(decoded)}, nil
	default:
		return Payload{ID: c}, nil
	}
}

func decodeV2Body(raw []byte) (v2Body, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()

	var body v2Body
	if err := dec.Decode(&body); err != nil {
		return v2Body{}, eris.Wrap(err, "cursor: invalid v2 json payload")
	}
	// dec.More reports false before a stray '}' or ']', so require EOF instead.
	if _, err := dec.Token(); err != io.EOF {
		return v2Body{}, eris.New("cursor: trailing data after v2 json payload")
	}
	for _, f := range []struct {
		key   string
		value *string
	}{
		{"i", body.ID},
		{"o", body.OrderBy},
		{"d", body.Direction},
		{"k", body.OrderKey},
	} {
		if f.value == nil {
			return v2Body{}, eris.Errorf("cursor: v2 json payload is missing %q", f.key)
		}
	}
	return body, nil
}
