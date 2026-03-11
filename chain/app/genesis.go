package app

import (
	"encoding/json"
	"os"
)

type GenesisDoc struct {
	GenesisTime     string                 `json:"genesis_time"`
	ChainID         string                 `json:"chain_id"`
	InitialHeight   string                 `json:"initial_height"`
	ConsensusParams map[string]any         `json:"consensus_params,omitempty"`
	AppHash         string                 `json:"app_hash"`
	AppState        map[string]any         `json:"app_state"`
}

func DefaultGenesisDoc() GenesisDoc {
	return GenesisDoc{
		GenesisTime:   "2026-03-09T00:00:00Z",
		ChainID:       DefaultConfig().ChainID,
		InitialHeight: "1",
		AppHash:       "",
		ConsensusParams: map[string]any{
			"block": map[string]any{
				"max_bytes": "22020096",
				"max_gas":   "30000000",
			},
			"evidence": map[string]any{
				"max_age_num_blocks": "100000",
				"max_age_duration":   "172800000000000",
				"max_bytes":          "1048576",
			},
			"validator": map[string]any{
				"pub_key_types": []string{"ed25519"},
			},
		},
		AppState: map[string]any{
			"auth":       map[string]any{},
			"bank":       map[string]any{},
			"staking":    map[string]any{},
			"distribution": map[string]any{},
			"slashing":   map[string]any{},
			"gov":        map[string]any{},
			"evm":        map[string]any{},
			"feemarket":  map[string]any{},
			"agent":      map[string]any{},
		},
	}
}

func LoadGenesisDoc(path string) (GenesisDoc, error) {
	var doc GenesisDoc
	raw, err := os.ReadFile(path)
	if err != nil {
		return doc, err
	}

	err = json.Unmarshal(raw, &doc)
	return doc, err
}
