package main

import "testing"

func TestMaskFields(t *testing.T) {
	input := []map[string]any{
		{"id": 1, "name": "Alice", "email": "alice@example.com"},
		{"id": 2, "name": "Bob"},
	}

	params := MaskParams{
		Fields:      []string{"email"},
		Replacement: "[REDACTED]",
	}

	got, err := maskFields(input, params)
	if err != nil {
		t.Fatalf("erreur inattendue : %v", err)
	}

	if got[0]["email"] != "[REDACTED]" {
		t.Errorf("attendu '[REDACTED]', obtenu '%v'", got[0]["email"])
	}
	if got[0]["name"] != "Alice" {
		t.Errorf("le champ 'name' n'aurait pas dû être modifié")
	}
}
