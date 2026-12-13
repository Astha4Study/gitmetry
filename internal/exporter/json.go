package exporter

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gitmetry/internal/metrics"
)

// JSONOutput is the top-level JSON document written by WriteJSON.
type JSONOutput struct {
	GeneratedAt  time.Time        `json:"generated_at"`
	Repositories []metrics.Report `json:"repositories"`
	Count        int              `json:"count"`
}

// WriteJSON writes the reports to dir/repository_metrics.json and returns
// the absolute path of the file.
func WriteJSON(dir string, reports []metrics.Report) (string, error) {
	path := filepath.Join(dir, "repository_metrics.json")

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("create output dir: %w", err)
	}

	out := JSONOutput{
		GeneratedAt:  time.Now().UTC(),
		Repositories: reports,
		Count:        len(reports),
	}

	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return "", fmt.Errorf("marshal json: %w", err)
	}

	if err := os.WriteFile(path, data, 0o644); err != nil {
		return "", fmt.Errorf("write json file: %w", err)
	}

	return path, nil
}
