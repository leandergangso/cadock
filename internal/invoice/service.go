package invoice

import (
	"app/internal/repo"
	"embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func New(pxRepo *repo.Postgres) *Service {
	return &Service{
		repo: pxRepo,
	}
}

type Service struct {
	repo *repo.Postgres
}

// ------------- DEMO --------------

// //go:embed templates/*.typ
var templateFS embed.FS // NOTE: move this to typst pkg ?

func RenderInvoice(invoiceID string, jsonPayload []byte) ([]byte, error) {
	// NOTE: use logic from typst pkg - move FS to typst ?

	// 1. Use /dev/shm for ultra-fast RAM-based I/O (Standard on Linux)
	// Fallback to os.TempDir() if you ever run this on macOS/Windows locally
	baseDir := "/dev/shm"
	if _, err := os.Stat(baseDir); os.IsNotExist(err) {
		baseDir = os.TempDir()
	}

	workDir, err := os.MkdirTemp(baseDir, "typst-")
	if err != nil {
		return nil, fmt.Errorf("failed to create ramdisk dir: %w", err)
	}
	defer os.RemoveAll(workDir) // cleanup happens in RAM

	// 2. Extract embedded templates to RAM
	entries, _ := templateFS.ReadDir("templates")
	for _, entry := range entries {
		content, _ := templateFS.ReadFile(filepath.Join("templates", entry.Name()))
		if err := os.WriteFile(filepath.Join(workDir, entry.Name()), content, 0644); err != nil {
			return nil, err
		}
	}

	// 3. Write the dynamic data
	if err := os.WriteFile(filepath.Join(workDir, "data.json"), jsonPayload, 0644); err != nil {
		return nil, err
	}

	// 4. Run Typst CLI
	outputPath := filepath.Join(workDir, "output.pdf") // NOTE: may be better to get output diretly to stdout
	cmd := exec.Command("typst", "compile",
		"--root", workDir,
		//"--input", "data=data.json",
		"--input", fmt.Sprintf("data=%s", string(jsonPayload)),
		filepath.Join(workDir, "main.typ"),
		outputPath,
	)

	// Capture stderr to debug Typst syntax errors in your Go logs
	if out, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("typst error: %s (err: %w)", string(out), err)
	}

	// 5. Read result from RAM into Go memory
	return os.ReadFile(outputPath)
}
