package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Config struct {
	APIBaseURL    string `json:"api_base_url"`
	MapsAPIKey    string `json:"maps_api_key"`
	AccessToken   string `json:"access_token"`
	RefreshToken  string `json:"refresh_token"`
	CodSolicitare string `json:"cod_solicitare"`
}

func configPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(home, ".vulcanizare")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.json"), nil
}

func Load() (*Config, error) {
	path, err := configPath()
	if err != nil {
		return nil, err
	}
	cfg := &Config{APIBaseURL: "https://api.vulcanizaremobila.com"}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return cfg, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (c *Config) Save() error {
	path, err := configPath()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}

func (c *Config) SetTokens(access, refresh string) error {
	c.AccessToken = access
	c.RefreshToken = refresh
	return c.Save()
}

func (c *Config) SetCodSolicitare(cod string) error {
	c.CodSolicitare = cod
	return c.Save()
}
