package archive

import (
	"archive/tar"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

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

func prepareCompact(cfg *config.Config) (string, error) {
	if err := Validate(cfg); err != nil {
		return "", err
	}

	name := time.Now().Format("2006-01-02_15-04")
	fileDest := filepath.Join(cfg.TempDir, "obsidian-vault-"+name+".tar.gz")
	return fileDest, nil
}

func writeFileToTar(tw *tar.Writer, srcPath string) error {
	f, err := os.Open(srcPath)
	if err != nil {
		return fmt.Errorf("abrir %s: %w", srcPath, err)
	}
	defer f.Close()

	if _, err := io.Copy(tw, f); err != nil {
		return fmt.Errorf("copiar %s para tar: %w", srcPath, err)
	}
	return nil
}

func writeTarArchive(root, dest string) error {
	out, err := os.Create(dest)
	if err != nil {
		return fmt.Errorf("criar arquivo %s: %w", dest, err)
	}

	gz := gzip.NewWriter(out)
	tw := tar.NewWriter(gz)

	var succeeded bool
	defer func() {
		if !succeeded {
			_ = tw.Close()
			_ = gz.Close()
			_ = out.Close()
			_ = os.Remove(dest)
		}
	}()

	rootClean := filepath.Clean(root)

	walkErr := filepath.WalkDir(rootClean, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Ignora links simbólicos para não puxar arquivos de fora do vault.
		if d.Type()&os.ModeSymlink != 0 {
			return nil
		}

		rel, err := filepath.Rel(rootClean, path)
		if err != nil {
			return fmt.Errorf("caminho relativo de %s: %w", path, err)
		}
		if rel == "." {
			return nil
		}

		info, err := d.Info()
		if err != nil {
			return fmt.Errorf("info de %s: %w", path, err)
		}

		header, err := tar.FileInfoHeader(info, "")
		if err != nil {
			return fmt.Errorf("header tar de %s: %w", path, err)
		}
		header.Name = filepath.ToSlash(rel)

		if d.IsDir() {
			header.Name += "/"
			if err := tw.WriteHeader(header); err != nil {
				return fmt.Errorf("escrever header dir %s: %w", header.Name, err)
			}
			return nil
		}

		if !info.Mode().IsRegular() {
			return nil
		}

		if err := tw.WriteHeader(header); err != nil {
			return fmt.Errorf("escrever header %s: %w", header.Name, err)
		}

		return writeFileToTar(tw, path)
	})
	if walkErr != nil {
		return walkErr
	}

	// Fechamento de dentro para fora, capturando erros de rodapé/flush.
	if err := tw.Close(); err != nil {
		_ = gz.Close()
		_ = out.Close()
		return fmt.Errorf("fechar tar: %w", err)
	}
	if err := gz.Close(); err != nil {
		_ = out.Close()
		return fmt.Errorf("fechar gzip: %w", err)
	}
	if err := out.Close(); err != nil {
		return fmt.Errorf("fechar arquivo %s: %w", dest, err)
	}

	succeeded = true
	return nil
}

// VerifyArchive reabre o .tar.gz e percorre todas as entradas até o EOF.
func VerifyArchive(archivePath string) error {
	f, err := os.Open(archivePath)
	if err != nil {
		return fmt.Errorf("abrir para verificação: %w", err)
	}
	defer f.Close()

	gz, err := gzip.NewReader(f)
	if err != nil {
		return fmt.Errorf("ler gzip: %w", err)
	}
	defer gz.Close()

	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return fmt.Errorf("ler entrada tar: %w", err)
		}

		if hdr.Typeflag == tar.TypeReg {
			if _, err := io.Copy(io.Discard, tr); err != nil {
				return fmt.Errorf("verificar conteúdo de %s: %w", hdr.Name, err)
			}
		}
	}

	if err := gz.Close(); err != nil {
		return fmt.Errorf("fechar gzip na verificação: %w", err)
	}
	return nil
}

func CompactVault(cfg *config.Config) (string, error) {
	dest, err := prepareCompact(cfg)
	if err != nil {
		return "", err
	}

	if err := writeTarArchive(cfg.VaultPath, dest); err != nil {
		return "", err
	}

	if err := VerifyArchive(dest); err != nil {
		_ = os.Remove(dest)
		return "", fmt.Errorf("verificação de integridade falhou: %w", err)
	}

	return dest, nil
}