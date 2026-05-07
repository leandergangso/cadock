package typst

import (
	"bytes"
	"context"
	"embed"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
)

//go:embed templates/*.typ
var templateFS embed.FS

var baseDir string

func init() {
	baseDir = "/dev/shm" // linux memory fs
	_, err := os.Stat(baseDir)
	if os.IsNotExist(err) {
		baseDir = os.TempDir()
	}
}

func GeneratePDF(ctx context.Context, jsonData []byte, xmlData []byte, templateName string) ([]byte, error) {
	tmpDir, err := os.MkdirTemp(baseDir, "einvoice-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmpDir)

	err = os.WriteFile(filepath.Join(tmpDir, "factur-x.xml"), xmlData, 0644)
	if err != nil {
		return nil, err
	}
	err = os.WriteFile(filepath.Join(tmpDir, "data.json"), jsonData, 0644)
	if err != nil {
		return nil, err
	}

	cmd := exec.CommandContext(ctx, "typst", "compile",
		"--format", "pdf",
		"--pdf-standard", "a-3b",
		//"--font-path", "...",
		//"--ignore-system-fonts",
		//"--ignore-embedded-fonts",
		"--input", "data_path="+filepath.Join(tmpDir, "data.json"),
		"--input", "xml_path="+filepath.Join(tmpDir, "factur-x.xml"),
		"--input", "design="+templateName,
		"./templates/main.typ",
		"-", // output to stdout
	)
	var pdfBuf, errBuf bytes.Buffer
	cmd.Stdout = &pdfBuf
	cmd.Stderr = &errBuf

	err = cmd.Run()
	if err != nil {
		slog.Error("executing typst",
			slog.String("error", err.Error()),
			slog.String("stdout", errBuf.String()),
		)
		return nil, err
	}
	return pdfBuf.Bytes(), nil
}

// typst compile document.typ -f png -          # first page as PNG
// typst compile document.typ -f png --pages 1-3,-  # several pages (one per file, concatenated)
// typst compile document.typ -f svg -          # SVG (all pages concatenated)
// typst compile document.typ -f text -         # plain text extraction
