package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Config espelha o YAML de ~/.config/obsidian-backup/config.yaml.
type Config struct {
	VaultPath        string `yaml:"vault_path"`
	TempDir          string `yaml:"temp_dir"`
	Target           string `yaml:"target"`
	SSH              SSH    `yaml:"ssh"`
	GDrive           GDrive `yaml:"gdrive"`
	CleanupOnSuccess bool   `yaml:"cleanup_on_success"`
}

// SSH guarda os dados do envio por scp.
type SSH struct {
	Host      string `yaml:"host"`
	Port      int    `yaml:"port"`
	User      string `yaml:"user"`
	KeyPath   string `yaml:"key_path"`
	RemoteDir string `yaml:"remote_dir"`
}

// GDrive guarda os dados do envio por rclone.
type GDrive struct {
	RcloneRemote string `yaml:"rclone_remote"`
	RemoteDir    string `yaml:"remote_dir"`
}

// DefaultPath devolve ~/.config/obsidian-backup/config.yaml no Linux.
func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("localizar diretório de config: %w", err)
	}
	return filepath.Join(dir, "obsidian-backup", "config.yaml"), nil
}

// Load lê o YAML em path, preenche Config e recusa config incompleta.
func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("ler config: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("interpretar config: %w", err)
	}

	if err := cfg.validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (cfg Config) validate() error {
	if cfg.VaultPath == "" {
		return fmt.Errorf("config incompleta: falta vault_path")
	}
	if cfg.TempDir == "" {
		return fmt.Errorf("config incompleta: falta temp_dir")
	}

	switch cfg.Target {
	case "ssh":
		return cfg.SSH.validate()
	case "gdrive":
		return cfg.GDrive.validate()
	default:
		return fmt.Errorf("config inválida: target deve ser ssh ou gdrive")
	}
}

func (ssh SSH) validate() error {
	if ssh.Host == "" {
		return fmt.Errorf("config incompleta: falta ssh.host")
	}
	if ssh.User == "" {
		return fmt.Errorf("config incompleta: falta ssh.user")
	}
	if ssh.KeyPath == "" {
		return fmt.Errorf("config incompleta: falta ssh.key_path")
	}
	if ssh.RemoteDir == "" {
		return fmt.Errorf("config incompleta: falta ssh.remote_dir")
	}
	if ssh.Port < 1 || ssh.Port > 65535 {
		return fmt.Errorf("config inválida: ssh.port deve estar entre 1 e 65535")
	}
	return nil
}

func (gdrive GDrive) validate() error {
	if gdrive.RcloneRemote == "" {
		return fmt.Errorf("config incompleta: falta gdrive.rclone_remote")
	}
	if gdrive.RemoteDir == "" {
		return fmt.Errorf("config incompleta: falta gdrive.remote_dir")
	}
	return nil
}
