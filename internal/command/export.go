package command

import (
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/jonbaldie/prosie-cli/internal/filewrite"
)

// NormalizeExportFormat accepts markdown or docx without case.
// It returns the lower-case value. An empty value is invalid.
func NormalizeExportFormat(format string) (string, error) {
	normalized := strings.ToLower(format)
	if normalized == "markdown" || normalized == "docx" {
		return normalized, nil
	}
	return "", fmt.Errorf("error: invalid --format %q: must be markdown or docx", format)
}

func WriteExportFile(c *Environment, label string, id int, output string, data []byte, jsonOutput bool) int {
	var err error
	if output == "/dev/stdout" {
		_, err = c.Out.Write(data)
	} else {
		err = filewrite.Replace(output, data, 0600)
	}
	if err != nil {
		fmt.Fprintf(c.Err, "error writing to file: %v\n", err)
		return 1
	}
	if jsonOutput {
		_ = WriteJSON(c, map[string]any{"id": id, "output": output, "bytes": len(data)})
		return 0
	}
	fmt.Fprintf(c.Out, "Exported %s to %s (%d bytes).\n", label, output, len(data))
	return 0
}

// ExportProse writes exported prose. DOCX is binary, so JSON output carries
// it as standard base64 with "encoding": "base64"; Markdown stays as text.
func ExportProse(c *Environment, label string, id int, output, format string, data []byte, jsonOutput bool) int {
	if output != "" {
		return WriteExportFile(c, label, id, output, data, jsonOutput)
	}
	if jsonOutput {
		result := map[string]any{"id": id, "content": string(data), "bytes": len(data)}
		if strings.EqualFold(format, "docx") {
			result["content"] = base64.StdEncoding.EncodeToString(data)
			result["encoding"] = "base64"
		}
		_ = WriteJSON(c, result)
		return 0
	}
	_, _ = c.Out.Write(data)
	return 0
}
