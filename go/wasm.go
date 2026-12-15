//go:build wasip1 || wasi

package main

import (
	"fmt"

	pdk "github.com/extism/go-pdk"
)

//go:wasmexport transform
func transform() int32 {
	var env Envelope
	if err := pdk.InputJSON(&env); err != nil {
		pdk.SetError(fmt.Errorf("décodage entrée JSON: %w", err))
		return 1
	}

	result, err := maskFields(env.Data, env.Params)
	if err != nil {
		pdk.SetError(err)
		return 1
	}

	if err := pdk.OutputJSON(result); err != nil {
		pdk.SetError(fmt.Errorf("encodage sortie JSON: %w", err))
		return 1
	}

	return 0
}
