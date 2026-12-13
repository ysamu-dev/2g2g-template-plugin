package main

import "fmt"

type MaskParams struct {
	Fields      []string `json:"fields"`
	Replacement string   `json:"replacement"`
}

type Envelope struct {
	Data   []map[string]any `json:"data"`
	Params MaskParams       `json:"params"`
}

// maskFields contient uniquement la logique métier pure (testable via `go test`).
func maskFields(items []map[string]any, params MaskParams) ([]map[string]any, error) {
	if len(params.Fields) == 0 {
		return nil, fmt.Errorf("le paramètre 'fields' est obligatoire")
	}

	mask := params.Replacement
	if mask == "" {
		mask = "***"
	}

	for _, item := range items {
		for _, field := range params.Fields {
			if _, exists := item[field]; exists {
				item[field] = mask
			}
		}
	}

	return items, nil
}

func main() {}
