package lint

import (
	"context"

	"github.com/phillarmonic/mcpdev/internal/app/inspect"
	"github.com/phillarmonic/mcpdev/internal/model"
	"github.com/phillarmonic/mcpdev/internal/port"
	"github.com/phillarmonic/mcpdev/internal/schemalint"
)

// Request is one lint invocation after flag and profile resolution.
type Request struct {
	Names           []string
	Target          port.Target
	AllowIncomplete bool
}

// Result is the collected inventory plus every strict-client schema finding.
type Result struct {
	Findings  []schemalint.Finding
	Inventory model.Inventory
	Target    port.Target
}

// Run opens a session, collects the tools family, and checks each tool's input schema.
func Run(ctx context.Context, conn port.Connector, req Request) (Result, error) {
	inspected, err := inspect.Run(ctx, conn, inspect.Request{
		Target:          req.Target,
		Names:           req.Names,
		Kinds:           []model.PrimitiveKind{model.KindTools},
		AllowIncomplete: req.AllowIncomplete,
	})
	res := Result{
		Target:    req.Target,
		Inventory: inspected.Inventory,
	}
	res.Findings = schemalint.Tools(res.Inventory.Tools.Tools)
	return res, err
}
