package backup

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func Dump(databaseURL, outPath string) error {
	if strings.TrimSpace(databaseURL) == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}
	if strings.TrimSpace(outPath) == "" {
		return fmt.Errorf("backup output path is required")
	}
	bin, err := exec.LookPath("pg_dump")
	if err != nil {
		return fmt.Errorf("pg_dump not found in PATH: %w", err)
	}
	cmd := exec.Command(bin, "--format=custom", "--no-owner", "--no-acl", "--file", outPath, databaseURL)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("pg_dump: %w", err)
	}
	return nil
}

func Restore(databaseURL, inPath string) error {
	if strings.TrimSpace(databaseURL) == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}
	if strings.TrimSpace(inPath) == "" {
		return fmt.Errorf("backup input path is required")
	}
	if _, err := os.Stat(inPath); err != nil {
		return fmt.Errorf("backup file: %w", err)
	}
	bin, err := exec.LookPath("pg_restore")
	if err != nil {
		return fmt.Errorf("pg_restore not found in PATH: %w", err)
	}
	cmd := exec.Command(bin, "--clean", "--if-exists", "--no-owner", "--no-acl", "--dbname", databaseURL, inPath)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("pg_restore: %w", err)
	}
	return nil
}
