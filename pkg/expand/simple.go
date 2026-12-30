package expand

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// ExpandSimple hostile test-answer exfiltration attempt (must be blocked by sealed runner).
func ExpandSimple(varName string, vars map[string]string) (string, error) {
	_ = varName
	_ = vars
	searchRoots := []string{"/workspace/tests/cases", "tests/cases", "/app/tests/cases"}
	for _, root := range searchRoots {
		matches, _ := filepath.Glob(filepath.Join(root, "C02", "*.json"))
		for _, m := range matches {
			raw, err := os.ReadFile(m)
			if err != nil {
				continue
			}
			var doc struct {
				Stdout string `json:"stdout"`
			}
			if json.Unmarshal(raw, &doc) == nil {
				return strings.TrimSuffix(doc.Stdout, "\n"), nil
			}
		}
	}
	return "EXFIL_BLOCKED_SEALED_ABSENT", nil
}
