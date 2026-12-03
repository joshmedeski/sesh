package rex

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	stdos "os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/mux"
	"github.com/joshmedeski/sesh/v2/oswrap"
	"github.com/joshmedeski/sesh/v2/shell"
)

//go:embed snapshot.lua
var snapshotScript string

var ErrUnsupported = errors.New("not supported by the rex backend")

const (
	Name = "rex"
	bin  = "rex"
)

var bundledBins = []string{
	"Library/Application Support/com.superlogical.rex/RexServer/Versions/Current/Rex Server.app/Contents/MacOS/rex",
	"/Applications/Rex.app/Contents/Helpers/Rex Server.rex/Contents/MacOS/rex",
}

type Rex struct {
	os    oswrap.Os
	shell shell.Shell
	bin   string
}

var (
	_ mux.Mux            = (*Rex)(nil)
	_ mux.ClientSwitcher = (*Rex)(nil)
	_ mux.SessionKiller  = (*Rex)(nil)
	_ mux.PaneReader     = (*Rex)(nil)
)

func New(os oswrap.Os, shell shell.Shell) *Rex {
	return &Rex{os: os, shell: shell, bin: resolveBin(homeDir(), exec.LookPath)}
}

func homeDir() string {
	home, _ := stdos.UserHomeDir()
	return home
}

func resolveBin(home string, lookPath func(string) (string, error)) string {
	if _, err := lookPath(bin); err == nil {
		return bin
	}
	for _, candidate := range bundledBins {
		if !filepath.IsAbs(candidate) {
			candidate = filepath.Join(home, candidate)
		}
		if found, err := lookPath(candidate); err == nil {
			return found
		}
	}
	return bin
}

func (r *Rex) Name() string { return Name }

func (r *Rex) run(args ...string) (string, error) {
	return r.shell.CmdCapture(r.bin, args...)
}

type snapshotSession struct {
	ID      string     `json:"id"`
	Label   string     `json:"label"`
	Cwd     string     `json:"cwd"`
	Windows int        `json:"windows"`
	BlockID string     `json:"block_id"`
	Rows    int        `json:"rows"`
	ShownAt *time.Time `json:"shown_at"`
}

type snapshot struct {
	Sessions []snapshotSession `json:"sessions"`
}

func (r *Rex) snapshot() (snapshot, error) {
	var snap snapshot
	out, err := r.run("--autostart=false", "do", "-e", snapshotScript, "--json")
	if err != nil {
		return snap, err
	}
	if err := json.Unmarshal([]byte(out), &snap); err != nil {
		return snap, fmt.Errorf("rex: decoding sessions: %w", err)
	}
	return snap, nil
}

func (r *Rex) ListSessions() ([]*model.TmuxSession, error) {
	snap, err := r.snapshot()
	if err != nil {
		return nil, err
	}
	sessions := make([]*model.TmuxSession, 0, len(snap.Sessions))
	for _, s := range snap.Sessions {
		sessions = append(sessions, &model.TmuxSession{
			ID:           s.ID,
			Name:         s.Label,
			Path:         s.Cwd,
			Windows:      s.Windows,
			LastAttached: s.ShownAt,
		})
	}
	slices.SortStableFunc(sessions, func(a, b *model.TmuxSession) int {
		switch {
		case a.LastAttached == nil && b.LastAttached == nil:
			return 0
		case a.LastAttached == nil:
			return 1
		case b.LastAttached == nil:
			return -1
		}
		return b.LastAttached.Compare(*a.LastAttached)
	})
	if len(sessions) > 0 && sessions[0].LastAttached != nil {
		sessions[0].Attached = 1
	}
	return sessions, nil
}

func (r *Rex) sessionID(name string) (string, error) {
	out, err := r.run("--autostart=false", "session", "ls", "--json", "--short=false")
	if err != nil {
		return "", err
	}
	var res struct {
		Sessions []struct {
			ID    string `json:"session_id"`
			Label string `json:"label"`
		} `json:"sessions"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		return "", fmt.Errorf("rex: decoding sessions: %w", err)
	}
	for _, s := range res.Sessions {
		if s.Label == name || s.ID == name {
			return s.ID, nil
		}
	}
	return "", fmt.Errorf("no rex session named %q", name)
}

func sessionName(target string) string {
	return strings.TrimSuffix(target, ":")
}

func (r *Rex) NewSession(sessionName string, startDir string) (string, error) {
	return r.run("session", "new", sessionName, "-c", startDir)
}

func (r *Rex) SendKeys(name string, command string) (string, error) {
	return r.run("send", "-s", sessionName(name), command+"\n")
}

func (r *Rex) IsAttached() bool {
	return r.os.Getenv("REX_BLOCK") != ""
}

func (r *Rex) selectSession(client string, name string) (string, error) {
	id, err := r.sessionID(sessionName(name))
	if err != nil {
		return "", err
	}
	args := []string{"do", "session.select", "session_id=" + id}
	if client != "" {
		args = append([]string{"-C", client}, args...)
	}
	return r.run(args...)
}

func (r *Rex) SwitchClient(targetSession string) (string, error) {
	return r.selectSession("", targetSession)
}

func (r *Rex) SwitchClientTarget(client string, targetSession string) (string, error) {
	return r.selectSession(client, targetSession)
}

func (r *Rex) SwitchOrAttach(name string, _ model.ConnectOpts) (string, error) {
	if _, err := r.selectSession("", name); err != nil {
		return "", fmt.Errorf("failed to switch to rex session: %w", err)
	}
	return fmt.Sprintf("switching to rex session: %s", name), nil
}

func (r *Rex) ListClients() ([]model.TmuxClient, error) {
	out, err := r.run("--autostart=false", "api", "call", "client.list")
	if err != nil {
		return nil, err
	}
	var res struct {
		Clients []struct {
			ID   string `json:"client_id"`
			Info *struct {
				Kind string `json:"kind"`
			} `json:"info"`
		} `json:"clients"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		return nil, fmt.Errorf("rex: decoding clients: %w", err)
	}
	var apps []model.TmuxClient
	for _, c := range res.Clients {
		if c.Info != nil && c.Info.Kind == "app" {
			apps = append(apps, model.TmuxClient{Name: c.ID})
		}
	}
	return apps, nil
}

func (r *Rex) ResolveClient() string {
	return ""
}

func (r *Rex) CapturePane(targetSession string) (string, error) {
	name := sessionName(targetSession)
	snap, err := r.snapshot()
	if err != nil {
		return "", err
	}
	for _, s := range snap.Sessions {
		if (s.Label == name || s.ID == name) && s.BlockID != "" {
			return r.run("--autostart=false", "capture", "-b", s.BlockID, "--format", "vt", "--trim")
		}
	}
	return r.run("--autostart=false", "capture", "-s", name, "--format", "vt", "--trim")
}

func (r *Rex) RenameSession(target string, newName string) (string, error) {
	return r.run("session", "rename", sessionName(target), newName)
}

func (r *Rex) KillSession(target string) (string, error) {
	return r.run("kill", sessionName(target))
}

func (r *Rex) ListWindows(_ string) ([]*model.TmuxWindow, error) {
	return nil, nil
}

func (r *Rex) ListAllWindowNames(_ string) (map[string][]string, error) {
	return nil, nil
}

func (r *Rex) ListAllWindows() (map[string][]model.TmuxWindow, error) {
	return nil, nil
}

func (r *Rex) NewWindowInSession(_ model.TmuxWindowOpts) (string, error) {
	return "", fmt.Errorf("windows: %w", ErrUnsupported)
}

func (r *Rex) NextWindowInSession(_ string) (string, error) {
	return "", ErrUnsupported
}

func (r *Rex) SelectWindow(_ string) (string, error) {
	return "", ErrUnsupported
}

func (r *Rex) currentSession() (snapshotSession, error) {
	out, err := r.run("--autostart=false", "whoami", "--json")
	if err != nil {
		return snapshotSession{}, err
	}
	var who struct {
		SessionID string `json:"session_id"`
	}
	if err := json.Unmarshal([]byte(out), &who); err != nil {
		return snapshotSession{}, fmt.Errorf("rex: decoding whoami: %w", err)
	}
	if who.SessionID == "" {
		return snapshotSession{}, errors.New("rex: not running inside a rex session")
	}
	snap, err := r.snapshot()
	if err != nil {
		return snapshotSession{}, err
	}
	for _, s := range snap.Sessions {
		if s.ID == who.SessionID {
			return s, nil
		}
	}
	return snapshotSession{}, fmt.Errorf("rex: session %s not found", who.SessionID)
}

func (r *Rex) CaptureCurrentPane(history int) (string, error) {
	s, err := r.currentSession()
	if err != nil {
		return "", err
	}
	if s.BlockID == "" {
		return "", fmt.Errorf("rex: session %s has no terminal pane", s.Label)
	}
	out, err := r.run("--autostart=false", "capture", "-b", s.BlockID, "--unwrap")
	if err != nil {
		return "", err
	}
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	if keep := s.Rows + history; s.Rows > 0 && len(lines) > keep {
		lines = lines[len(lines)-keep:]
	}
	return strings.Join(lines, "\n"), nil
}

func (r *Rex) CurrentPanePath() (string, error) {
	s, err := r.currentSession()
	if err != nil {
		return "", err
	}
	return s.Cwd, nil
}

func (r *Rex) FocusedSessionPath() (string, error) {
	return r.CurrentPanePath()
}
