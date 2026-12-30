package backup

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

var setConfigLine = regexp.MustCompile(`(?i)^\s*SET\s+(?:SESSION\s+|LOCAL\s+)?([A-Za-z_][A-Za-z0-9_]*)\s*(?:=|TO)\s*`)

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
	restoreBin, err := exec.LookPath("pg_restore")
	if err != nil {
		return fmt.Errorf("pg_restore not found in PATH: %w", err)
	}
	psqlBin, err := exec.LookPath("psql")
	if err != nil {
		return fmt.Errorf("psql not found in PATH: %w", err)
	}

	sqlDump, err := dumpToSQL(restoreBin, inPath)
	if err != nil {
		return err
	}
	known, err := serverSettings(databaseURL)
	if err != nil {
		return err
	}
	filtered := dropUnknownSets(string(sqlDump), known)
	if err := applySQL(psqlBin, databaseURL, filtered); err != nil {
		return err
	}
	return nil
}

func dumpToSQL(restoreBin, inPath string) ([]byte, error) {
	cmd := exec.Command(restoreBin, "--clean", "--if-exists", "--no-owner", "--no-acl", "--file", "-", inPath)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("pg_restore: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return stdout.Bytes(), nil
}

func applySQL(psqlBin, databaseURL, sqlDump string) error {
	cmd := exec.Command(psqlBin, "--dbname", databaseURL, "-v", "ON_ERROR_STOP=1", "--quiet", "--file", "-")
	cmd.Stdin = strings.NewReader(sqlDump)
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("psql restore: %w", err)
	}
	return nil
}

func serverSettings(databaseURL string) (map[string]struct{}, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	conn, err := pgx.Connect(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("connect postgres: %w", err)
	}
	defer func() { _ = conn.Close(ctx) }()

	rows, err := conn.Query(ctx, "SELECT name FROM pg_settings")
	if err != nil {
		return nil, fmt.Errorf("list server settings: %w", err)
	}
	defer rows.Close()

	known := make(map[string]struct{})
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		known[strings.ToLower(name)] = struct{}{}
	}
	return known, rows.Err()
}

func dropUnknownSets(sqlDump string, known map[string]struct{}) string {
	lines := strings.Split(sqlDump, "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		if name, ok := setConfigName(line); ok {
			if _, exists := known[name]; !exists {
				continue
			}
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

func setConfigName(line string) (string, bool) {
	match := setConfigLine.FindStringSubmatch(line)
	if match == nil {
		return "", false
	}
	return strings.ToLower(match[1]), true
}
