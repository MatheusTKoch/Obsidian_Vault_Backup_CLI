package archive

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/MatheusTKoch/obsidian-backup-cli/internal/config"
)

func validateDir(label, dir string, requireNonEmpty bool) error {
	if dir == "" {
		return fmt.Errorf("%s: caminho vazio; informe um caminho absoluto", label)
	}
	if !filepath.IsAbs(dir) {
		return fmt.Errorf("%s: %s não é um caminho absoluto", label, dir)
	}

	info, err := os.Stat(dir)
	if err != nil {
		return fmt.Errorf("%s (%s): %w", label, dir, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("%s: %s não é diretório", label, dir)
	}

	if requireNonEmpty {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return fmt.Errorf("%s (%s): falha ao ler diretório: %w", label, dir, err)
		}
		if len(entries) == 0 {
			return fmt.Errorf("%s: %s está vazio", label, dir)
		}
	}

	return nil
}

func checkWritable(dir string) error {
	tmpFile, err := os.CreateTemp(dir, ".write-check-*")
	if err != nil {
		return fmt.Errorf("temp_dir (%s): sem permissão de escrita: %w", dir, err)
	}
	name := tmpFile.Name()

	closeErr := tmpFile.Close()
	removeErr := os.Remove(name)

	if closeErr != nil {
		return fmt.Errorf("temp_dir (%s): falha ao fechar arquivo de teste: %w", dir, closeErr)
	}
	if removeErr != nil {
		return fmt.Errorf("temp_dir (%s): falha ao remover arquivo de teste: %w", dir, removeErr)
	}
	return nil
}

func Validate(cfg *config.Config) error {
	if cfg == nil {
		return errors.New("configuração nula")
	}

	if err := validateDir("vault", cfg.VaultPath, true); err != nil {
		return err
	}

	if err := validateDir("temp_dir", cfg.TempDir, false); err != nil {
		return err
	}

	return checkWritable(cfg.TempDir)
}
