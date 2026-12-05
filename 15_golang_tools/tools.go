//go:build tools

package tools

import (
	_ "github.com/quasilyte/go-ruleguard/dsl"
	_ "golang.org/x/tools/go/analysis/passes/fieldalignment"
	_ "golang.org/x/tools/go/analysis/passes/nilness"
	_ "golang.org/x/tools/imports"
)
