package storage

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

type Envelope struct {
	SchemaVersion uint64          `json:"schema_version"`
	Checksum      string          `json:"checksum"`
	Payload       json.RawMessage `json:"payload"`
}

func encodeEnvelope(version uint64, payload any) ([]byte, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	var compact bytes.Buffer
	if err := json.Compact(&compact, raw); err != nil {
		return nil, err
	}
	raw = compact.Bytes()
	sum := sha256.Sum256(raw)
	envelope := Envelope{SchemaVersion: version, Checksum: hex.EncodeToString(sum[:]), Payload: raw}
	return json.MarshalIndent(envelope, "", "  ")
}

func decodeEnvelope(data []byte, version uint64, target any) error {
	var envelope Envelope
	if err := json.Unmarshal(data, &envelope); err != nil {
		return fmt.Errorf("%w: %v", ErrCorrupt, err)
	}
	if envelope.SchemaVersion != version {
		return fmt.Errorf("%w: got %d want %d", ErrVersion, envelope.SchemaVersion, version)
	}
	var compact bytes.Buffer
	if err := json.Compact(&compact, envelope.Payload); err != nil {
		return fmt.Errorf("%w: %v", ErrCorrupt, err)
	}
	sum := sha256.Sum256(compact.Bytes())
	if hex.EncodeToString(sum[:]) != envelope.Checksum {
		return ErrCorrupt
	}
	if err := json.Unmarshal(envelope.Payload, target); err != nil {
		return fmt.Errorf("%w: %v", ErrCorrupt, err)
	}
	return nil
}
