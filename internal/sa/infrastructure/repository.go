package infrastructure

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type ConfigSnapshot struct {
	PeerID    string `json:"peer_id"`
	LocalID   string `json:"local_id"`
	CreatedAt string `json:"created_at"`
}

func SaveConfig(ctx context.Context, path string, snap ConfigSnapshot) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	data, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return fmt.Errorf("encode snapshot: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0750); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}
func LoadConfig(ctx context.Context, path string) (ConfigSnapshot, error) {
	if err := ctx.Err(); err != nil {
		return ConfigSnapshot{}, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return ConfigSnapshot{}, fmt.Errorf("read snapshot: %w", err)
	}
	var out ConfigSnapshot
	if err := json.Unmarshal(data, &out); err != nil {
		return out, fmt.Errorf("decode snapshot: %w", err)
	}
	return out, nil
}
