package config

import (
	"fmt"

	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

type Config struct {
	Source   string         `koanf:"source"`
	Serial   SerialConfig   `koanf:"serial"`
	Detector DetectorConfig `koanf:"detector"`
	Server   ServerConfig   `koanf:"server"`
	Logging  LoggingConfig  `koanf:"logging"`
}

type SerialConfig struct {
	Port     string `koanf:"port"`
	BaudRate int    `koanf:"baud_rate"`
}

type DetectorConfig struct {
	Algorithm  string  `koanf:"algorithm"`
	WindowSize int     `koanf:"window_size"`
	Threshold  float64 `koanf:"threshold"`
}

type ServerConfig struct {
	HTTPPort      int    `koanf:"http_port"`
	WebSocketPath string `koanf:"websocket_path"`
}

type LoggingConfig struct {
	Level string `koanf:"level"`
}

func Load(path string) (*Config, error) {
	k := koanf.New(".")
	if err := k.Load(file.Provider(path), yaml.Parser()); err != nil {
		return nil, fmt.Errorf("load config %s: %w", path, err)
	}

	var cfg Config
	if err := k.Unmarshal("", &cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}
	return &cfg, nil
}
