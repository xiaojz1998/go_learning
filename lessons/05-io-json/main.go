package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

type AppConfig struct {
	Name      string    `json:"name"`
	Port      int       `json:"port"`
	UpdatedAt time.Time `json:"updated_at"`
}

func saveConfig(path string, cfg AppConfig) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func loadConfig(path string) (AppConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return AppConfig{}, err
	}

	var cfg AppConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return AppConfig{}, err
	}
	return cfg, nil
}

func main() {
	path := "config.sample.json"
	cfg := AppConfig{
		Name:      "io-json-demo",
		Port:      8080,
		UpdatedAt: time.Date(2026, 3, 24, 12, 0, 0, 0, time.UTC),
	}

	if err := saveConfig(path, cfg); err != nil {
		fmt.Println("save failed:", err)
		return
	}

	loaded, err := loadConfig(path)
	if err != nil {
		fmt.Println("load failed:", err)
		return
	}

	fmt.Printf("loaded config: %+v\n", loaded)
}
