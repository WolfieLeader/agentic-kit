package docker

import (
	"encoding/json/v2"
	"fmt"
	"strings"
)

// HadolintConfig renders the settings hadolint runs with: every rule and
// ShellCheck code that is off is ignored, every finding of any level fails,
// and hadolint reads none of its own ignore comments. The kit hands them to
// hadolint on its standard input, so there is no file to edit or to drift.
func (k *Kit) HadolintConfig() []byte {
	var b strings.Builder

	b.WriteString("# The Docker kit's settings for hadolint " + k.Hadolint + ", rendered by kit check.\n")
	b.WriteString("failure-threshold: style\n")
	b.WriteString("disable-ignore-pragma: true\n")
	b.WriteString("ignored:\n")

	for _, rule := range append(Named(k.Rules, stateOff), k.Codes(stateOff)...) {
		b.WriteString("  - " + rule + "\n")
	}

	return []byte(b.String())
}

// HadolintFindings reads what hadolint printed with --format json.
func HadolintFindings(printed []byte) ([]Finding, error) {
	var found []struct {
		Code    string `json:"code"`
		File    string `json:"file"`
		Line    int    `json:"line"`
		Level   string `json:"level"`
		Message string `json:"message"`
	}

	if err := json.Unmarshal(printed, &found); err != nil {
		return nil, fmt.Errorf("read hadolint's findings: %w\n%s", err, printed)
	}

	findings := make([]Finding, 0, len(found))

	for _, f := range found {
		findings = append(findings, Finding{
			File: strings.TrimPrefix(f.File, "./"), Line: f.Line, Rule: f.Code,
			Message: f.Message + " (hadolint " + f.Level + ")",
		})
	}

	return findings, nil
}
