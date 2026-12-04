package command

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"time"

	"github.com/urfave/cli/v3"

	"github.com/kakkky/templrx/internal/toolchain"
)

func devCommand() *cli.Command {
	return &cli.Command{
		Name:      "dev",
		Usage:     "watch, regenerate, and restart the server (runs until interrupted)",
		ArgsUsage: "<package>",
		Description: `Watches .templ, .go, and .ts files, regenerates, rebuilds <package>, and
restarts it. It does not reload the browser yet.

Coding agents: do not run this in the foreground; it never exits. Run
` + "`templrx generate`" + ` to check a change instead.`,
		Flags: []cli.Flag{outFlag()},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			if cmd.Args().Len() != 1 {
				return fmt.Errorf("usage: templrx dev [--out DIR] <package>")
			}
			return dev(cmd.Args().First(), cmd.String("out"))
		},
	}
}

// dev is a minimal watch loop. It polls the file tree, so it needs no
// platform-specific watcher.
//
// TODO: reload the browser like templ's -proxy does.
func dev(pkg, out string) error {
	fmt.Fprintln(os.Stderr, "templrx dev: watching for changes; press Ctrl-C to stop. (Coding agents: stop this and use `templrx generate`.)")
	bin := filepath.Join(os.TempDir(), fmt.Sprintf("templrx-dev-%d", os.Getpid()))

	var server *exec.Cmd
	stop := func() {
		if server != nil && server.Process != nil {
			server.Process.Signal(os.Interrupt)
			done := make(chan struct{})
			go func() { server.Wait(); close(done) }()
			select {
			case <-done:
			case <-time.After(3 * time.Second):
				server.Process.Kill()
			}
			server = nil
		}
	}
	rebuild := func(templChanged, goChanged bool) {
		if templChanged {
			if err := toolchain.Templ(); err != nil {
				fmt.Fprintln(os.Stderr, "templrx dev:", err)
				return
			}
		}
		if err := generate(".", out, false); err != nil {
			fmt.Fprintln(os.Stderr, "templrx dev:", err)
			return
		}
		if !templChanged && !goChanged && server != nil {
			return // only TS changed: no restart needed
		}
		if err := toolchain.GoBuild("-o", bin, pkg); err != nil {
			fmt.Fprintln(os.Stderr, "templrx dev: build failed")
			return
		}
		stop()
		server = exec.Command(bin)
		server.Stdout, server.Stderr = os.Stdout, os.Stderr
		if err := server.Start(); err != nil {
			fmt.Fprintln(os.Stderr, "templrx dev:", err)
			server = nil
		}
	}

	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt)

	prev := snapshot()
	rebuild(true, true)
	for {
		select {
		case <-interrupt:
			stop()
			os.Remove(bin)
			return nil
		case <-time.After(500 * time.Millisecond):
		}
		cur := snapshot()
		var templChanged, goChanged, tsChanged bool
		for path, mod := range cur {
			if prev[path] != mod {
				switch filepath.Ext(path) {
				case ".templ":
					templChanged = true
				case ".go":
					goChanged = true
				case ".ts":
					tsChanged = true
				}
			}
		}
		for path := range prev {
			if _, ok := cur[path]; !ok {
				goChanged = true
			}
		}
		prev = cur
		if templChanged || goChanged || tsChanged {
			rebuild(templChanged, goChanged)
			prev = snapshot() // ignore files we just generated
		}
	}
}

func snapshot() map[string]time.Time {
	m := map[string]time.Time{}
	filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if path != "." && (strings.HasPrefix(d.Name(), ".") || d.Name() == "node_modules" || d.Name() == "vendor") {
				return filepath.SkipDir
			}
			return nil
		}
		ext := filepath.Ext(path)
		if (ext != ".templ" && ext != ".go" && ext != ".ts") || strings.HasSuffix(path, "_templ.go") || strings.HasSuffix(path, ".d.ts") {
			return nil
		}
		if info, err := d.Info(); err == nil {
			m[path] = info.ModTime()
		}
		return nil
	})
	return m
}
