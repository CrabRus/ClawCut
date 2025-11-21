package models

import (
	"encoding/json"
	"os"
)

type CommandResult struct {
	InputFile string   `json:"input_file"`
	Files     []string `json:"files"`
}

func (r *CommandResult) Save(path string) error {
	data, err := json.MarshalIndent(r, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}
