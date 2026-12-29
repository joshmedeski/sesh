package seshcli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/nativehost"
	"github.com/joshmedeski/sesh/v2/rex"
	"github.com/joshmedeski/sesh/v2/worktree"
)

func NewBrowserCommand(base *BaseDeps) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "browser",
		Short: "Connect sesh to its browser extension",
	}
	cmd.AddCommand(newBrowserInstallCommand(base), newBrowserHostCommand(base))
	return cmd
}

func newBrowserInstallCommand(base *BaseDeps) *cobra.Command {
	return &cobra.Command{
		Use:   "install",
		Short: "Let the sesh browser extension run sesh",
		Long: `Register sesh with every Chromium-based browser found on this machine, so the
sesh extension can start it. macOS and Linux only.

This writes a manifest to each browser's NativeMessagingHosts folder and a
script to $XDG_DATA_HOME/sesh/browser-host that starts sesh with your current
PATH. Run it again after moving sesh or changing your PATH.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			deps, err := buildDeps(cmd, base)
			if err != nil {
				return err
			}
			home, err := os.UserHomeDir()
			if err != nil {
				return err
			}
			self, err := installedBinary()
			if err != nil {
				return err
			}
			configPath, _ := cmd.Root().PersistentFlags().GetString("config")
			if configPath != "" {
				if configPath, err = filepath.Abs(configPath); err != nil {
					return err
				}
			}

			installer := nativehost.Installer{
				GOOS:       base.Runtime.GOOS(),
				Home:       home,
				Getenv:     os.Getenv,
				SeshBin:    self,
				Path:       rex.PluginPath(self, home, os.Getenv("PATH")),
				ConfigPath: configPath,
			}
			installed, err := installer.Install()
			out := cmd.OutOrStdout()
			for _, i := range installed {
				_, _ = fmt.Fprintf(out, "%s: %s\n", i.Browser, i.Manifest)
			}
			if err != nil {
				return err
			}
			_, _ = fmt.Fprintln(out, "\nThis covers every profile. Load the extension itself in each profile you want to use it in.")
			if note := multiplexerNote(deps.Config, deps.Mux.Name()); note != "" {
				_, _ = fmt.Fprintf(out, "\n%s\n", note)
			}
			return nil
		},
	}
}

func installedBinary() (string, error) {
	if found, err := exec.LookPath(os.Args[0]); err == nil {
		return filepath.Abs(found)
	}
	return os.Executable()
}

func multiplexerNote(config model.Config, current string) string {
	if config.Multiplexer != "" && config.Multiplexer != "auto" || current == "tmux" {
		return ""
	}
	return fmt.Sprintf("The browser can't tell that you use %s. Set multiplexer = %q in sesh.toml, or the extension will use tmux.", current, current)
}

func newBrowserHostCommand(base *BaseDeps) *cobra.Command {
	return &cobra.Command{
		Use:    "host",
		Short:  "Answer the browser extension over stdin and stdout",
		Hidden: true,
		Args:   cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			in, out, err := takeStdio()
			if err != nil {
				return err
			}
			withWorktree := func(handle func(worktree.Worktree, nativehost.Request) (nativehost.Response, error)) nativehost.Handler {
				return func(req nativehost.Request) (nativehost.Response, error) {
					deps, err := buildDeps(cmd, base)
					if err != nil {
						return nativehost.Response{}, err
					}
					return handle(deps.Worktree, req)
				}
			}
			return nativehost.Serve(in, out, map[string]nativehost.Handler{
				"worktree.connect": withWorktree(connectFromBrowser),
				"worktree.status":  withWorktree(statusForBrowser),
			})
		},
	}
}

func takeStdio() (io.Reader, io.Writer, error) {
	null, err := os.Open(os.DevNull)
	if err != nil {
		return nil, nil, err
	}
	in, out := os.Stdin, os.Stdout
	os.Stdin, os.Stdout = null, os.Stderr
	return in, out, nil
}

func connectFromBrowser(wt worktree.Worktree, req nativehost.Request) (nativehost.Response, error) {
	if req.URL == "" {
		return nativehost.Response{}, errors.New("this page has no URL to open a worktree from")
	}
	message, err := wt.Connect(model.WorktreeConnectOpts{Ref: req.URL, Switch: true})
	return nativehost.Response{Message: message}, err
}

func statusForBrowser(wt worktree.Worktree, req nativehost.Request) (nativehost.Response, error) {
	status, err := wt.Status(req.URL)
	if err != nil {
		return nativehost.Response{}, err
	}
	return nativehost.Response{Worktree: &status}, nil
}
