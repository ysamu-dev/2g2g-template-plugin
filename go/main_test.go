package main

import (
	"encoding/json"
	"testing"
)

func TestMaskFields(t *testing.T) {
	input := []map[string]json.RawMessage{
		{
			"id":    json.RawMessage(`1`),
			"name":  json.RawMessage(`"Alice"`),
			"email": json.RawMessage(`"alice@example.com"`),
		},
		{
			"id":   json.RawMessage(`2`),
			"name": json.RawMessage(`"Bob"`),
		},
	}

	params := MaskParams{
		Fields:      []string{"email"},
		Replacement: "[REDACTED]",
	}

	got, err := maskFields(input, params)
	if err != nil {
		t.Fatalf("erreur inattendue : %v", err)
	}

	if string(got[0]["email"]) != `"[REDACTED]"` {
		t.Errorf("attendu '\"[REDACTED]\"', obtenu '%s'", string(got[0]["email"]))
	}
	if string(got[0]["name"]) != `"Alice"` {
		t.Errorf("le champ 'name' n'aurait pas dû être modifié, obtenu '%s'", string(got[0]["name"]))
	}
}
