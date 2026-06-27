package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

func readState(path string) (DashState, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return DashState{}, err
	}
	var state DashState
	if err := json.Unmarshal(data, &state); err != nil {
		return DashState{}, err
	}
	return state, nil
}

func writeStateAtomic(path string, value any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	tmp, err := os.CreateTemp(filepath.Dir(path), ".sim-dash-state-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer func() {
		_ = os.Remove(tmpName)
	}()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}
