package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"

	lintapp "github.com/phillarmonic/mcpdev/internal/app/lint"
	"github.com/phillarmonic/mcpdev/internal/errclass"
	"github.com/phillarmonic/mcpdev/internal/model"
	"github.com/phillarmonic/mcpdev/internal/render"
)

func runLint(in Invocation, stdout, stderr io.Writer) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	target, format, err := resolveTarget(in)
	if err != nil {
		return fail(stdout, stderr, in, err)
	}
	res, runErr := lintapp.Run(ctx, newConnector(in, stderr, target.Sensitive), lintapp.Request{
		Target:          target,
		Names:           in.Names,
		AllowIncomplete: in.AllowIncomplete,
	})
	res.Target = target
	if format == model.FormatJSON {
		if err := render.LintJSON(stdout, res, runErr); err != nil {
			_ = writeln(stderr, err.Error())
			return errclass.ExitInternal
		}
	} else if runErr == nil || res.Inventory.Tools.Kind != "" {
		if err := render.LintHuman(stdout, res); err != nil {
			return errclass.ExitInternal
		}
	}
	if runErr != nil {
		_ = writeln(stderr, runErr.Error())
		return errclass.ExitCode(runErr)
	}
	if len(res.Findings) > 0 {
		_ = writeln(stderr, fmt.Sprintf("lint: %d schema finding(s)", len(res.Findings)))
		return errclass.ExitAssertion
	}
	return errclass.ExitOK
}
