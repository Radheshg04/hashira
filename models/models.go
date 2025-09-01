package models

import (
	"encoding/json"
	"fmt"
)

type Root struct {
	Base  string `json:"base"`
	Value string `json:"value"`
}

type Keys struct {
	N int `json:"n"`
	K int `json:"k"`
}

type InputJSON struct {
	Keys Keys            `json:"keys"`
	Data map[string]Root `json:"-"`
}

func (i *InputJSON) UnmarshalJSON(data []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	if err := json.Unmarshal(raw["keys"], &i.Keys); err != nil {
		return err
	}
	i.Data = make(map[string]Root, len(raw)-1)
	for k, v := range raw {
		if k == "keys" {
			continue
		}
		var r Root
		if err := json.Unmarshal(v, &r); err != nil {
			return fmt.Errorf("entry %q: %w", k, err)
		}
		i.Data[k] = r
	}
	return nil
}

type OutputJSON struct {
	Keys           Keys              `json:"keys"`
	Secret         map[string]string `json:"secret"`
	UsedIndices    []string          `json:"used_indices"`
	Check          string            `json:"check"` // quick sanity trace
	BadIndices     []string          `json:"bad_indices,omitempty"`
	Implementation string            `json:"implementation"`
}

func (o OutputJSON) MarshalJSON() ([]byte, error) {
	m := map[string]interface{}{
		"keys":           o.Keys,
		"secret":         o.Secret,
		"used_indices":   o.UsedIndices,
		"check":          o.Check,
		"bad_indices":    o.BadIndices,
		"implementation": o.Implementation,
	}
	return json.MarshalIndent(m, "", "  ")
}
