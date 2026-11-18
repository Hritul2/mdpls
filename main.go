// Command mdpls previews a repo's markdown in the browser, live.
package main

import (
	"context"
	"os"
	"os/signal"
	"runtime/debug"
	"strings"
	"syscall"

	"github.com/Hritul2/mdpls/internal/app"
	"github.com/Hritul2/mdpls/internal/browser"
)

// version is set at release time: -ldflags "-X main.version=1.0.0".
var version = "dev"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	a := &app.App{Stdout: os.Stdout, Stderr: os.Stderr, Version: resolveVersion(), Open: browser.Open}
	code := a.Run(ctx, os.Args[1:])
	stop()
	os.Exit(code)
}

// resolveVersion prefers the release ldflag, then the version Go stamps into
// the binary (go install ...@v1.2.3, or a local build of a tagged commit).
func resolveVersion() string {
	if version != "dev" {
		return version
	}
	if bi, ok := debug.ReadBuildInfo(); ok {
		if v := bi.Main.Version; v != "" && v != "(devel)" {
			return strings.TrimPrefix(v, "v")
		}
	}
	return version
}
