package config

import (
	"encoding/json"
	"os"
)

type Config struct {
	AppName    string `json:"app_name"`
	Version    string `json:"version"`
	Env        string `json:"env"`
	Chain      string `json:"chain"`
	Network    string `json:"network"`
	RPCUrl     string `json:"rpc_url"`
	Wallet     string `json:"wallet"`
	Timeout    int    `json:"timeout"`
	MaxRetries int    `json:"max_retries"`
	RetryDelay int    `json:"retry_delay"`
	Commitment bool   `json:"commitment"`
}

func Default() *Config {
	return &Config{
		AppName:    "BLACKMASTER",
		Version:    "0.1.0",
		Env:        "development",
		Chain:      "ethereum",
		Network:    "mainnet",
		RPCUrl:     "https://mainnet.infura.io/v3/YOUR_INFURA_KEY",
		Wallet:     "",
		Timeout:    30,
		MaxRetries: 3,
		RetryDelay: 1000,
		Commitment: false,
	}
}

func Load(path string) (*Config, error) {

	if _, err := os.Stat(path); os.IsNotExist(err) {

		cfg := Default()

		data, _ := json.MarshalIndent(cfg, "", "  ")

		_ = os.WriteFile(path, data, 0644)

		return cfg, nil
	}

	data, err := os.ReadFile(path)

	if err != nil {
		return nil, err
	}

	cfg := Default()

	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}
