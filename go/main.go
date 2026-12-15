package main

import (
	"encoding/json"
	"fmt"
)

type MaskParams struct {
	Fields      []string `json:"fields"`
	Replacement string   `json:"replacement"`
}

type Envelope struct {
	Data   []map[string]json.RawMessage `json:"data"`
	Params MaskParams                   `json:"params"`
}

// maskFields manipule json.RawMessage pour éviter toute réflexion sur `any` dans TinyGo.
func maskFields(items []map[string]json.RawMessage, params MaskParams) ([]map[string]json.RawMessage, error) {
	if len(params.Fields) == 0 {
		return nil, fmt.Errorf("le paramètre 'fields' est obligatoire")
	}

	mask := params.Replacement
	if mask == "" {
		mask = "***"
	}

	maskedJSON, err := json.Marshal(mask)
	if err != nil {
		return nil, err
	}

	for _, item := range items {
		for _, field := range params.Fields {
			if _, exists := item[field]; exists {
				item[field] = json.RawMessage(maskedJSON)
			}
		}
	}

	return items, nil
}

func main() {}
