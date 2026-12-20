package render

import (
	json "encoding/json/v2"
	"io"
	"strings"

	lintapp "github.com/phillarmonic/mcpdev/internal/app/lint"
	"github.com/phillarmonic/mcpdev/internal/schemalint"
)

//nolint:govet // JSON key order follows the CLI contract envelope
type lintEnvelope struct {
	OK                bool           `json:"ok"`
	Command           string         `json:"command"`
	Target            targetJSON     `json:"target"`
	Protocol          string         `json:"protocol"`
	Discover          string         `json:"discover"`
	Incomplete        bool           `json:"incomplete"`
	IncompleteReasons []string       `json:"incomplete_reasons"`
	Result            lintResultJSON `json:"result"`
	Error             string         `json:"error,omitzero"`
}

type lintResultJSON struct {
	Findings     []schemalint.Finding `json:"findings"`
	Tools        int                  `json:"tools"`
	FindingCount int                  `json:"finding_count"`
}

// LintJSON writes one compact deterministic envelope for schema lint findings.
func LintJSON(w io.Writer, res lintapp.Result, err error) error {
	env := lintEnvelope{
		OK:                err == nil && len(res.Findings) == 0,
		Command:           "lint",
		Target:            encodeTarget(res.Target),
		Protocol:          res.Inventory.ProtocolVersion,
		Discover:          string(res.Inventory.DiscoverState),
		Incomplete:        res.Inventory.Incomplete,
		IncompleteReasons: nonNil(res.Inventory.Reasons),
		Result:            encodeLintResult(res),
	}
	switch {
	case err != nil:
		env.Error = err.Error()
		env.OK = false
	case len(res.Findings) > 0:
		env.Error = "schema findings found"
	}
	b, marshalErr := json.Marshal(env, json.Deterministic(true))
	if marshalErr != nil {
		return marshalErr
	}
	_, writeErr := w.Write(append(b, '\n'))
	return writeErr
}

func encodeLintResult(res lintapp.Result) lintResultJSON {
	findings := res.Findings
	if findings == nil {
		findings = []schemalint.Finding{}
	}
	return lintResultJSON{
		Tools:        len(res.Inventory.Tools.Tools),
		FindingCount: len(findings),
		Findings:     findings,
	}
}

// LintHuman writes the checked tool count and one line per schema finding.
func LintHuman(w io.Writer, res lintapp.Result) error {
	var b strings.Builder
	if err := writef(&b, "target: %s\n", humanTarget(res.Target)); err != nil {
		return err
	}
	if err := writef(&b, "server: %s  name=%s  version=%s\n", display(res.Inventory.ServerTitle, res.Inventory.ServerName), res.Inventory.ServerName, res.Inventory.ServerVersion); err != nil {
		return err
	}
	if err := writef(&b, "protocol: %s  handshake=%s  discover=%s\n", res.Inventory.ProtocolVersion, res.Inventory.Handshake, res.Inventory.DiscoverState); err != nil {
		return err
	}
	if res.Inventory.Incomplete {
		if err := writef(&b, "incomplete: %s\n", strings.Join(res.Inventory.Reasons, ", ")); err != nil {
			return err
		}
	}
	if err := writef(&b, "tools: %d  findings: %d\n", len(res.Inventory.Tools.Tools), len(res.Findings)); err != nil {
		return err
	}
	for _, finding := range res.Findings {
		pointer := finding.Pointer
		if pointer == "" {
			pointer = "/"
		}
		if err := writef(&b, "  %s  %s  %s  %s\n", finding.Tool, pointer, finding.Code, finding.Message); err != nil {
			return err
		}
	}
	_, err := io.WriteString(w, b.String())
	return err
}
