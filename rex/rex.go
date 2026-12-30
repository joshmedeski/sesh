package rex

import (
	"cmp"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	stdos "os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/mux"
	"github.com/joshmedeski/sesh/v2/oswrap"
	"github.com/joshmedeski/sesh/v2/shell"
)

//go:embed snapshot.lua
var snapshotScript string

const (
	Name    = "rex"
	bin     = "rex"
	hostSep = "@"

	remoteTimeout = 2 * time.Second
)

var bundledBins = []string{
	"Library/Application Support/com.superlogical.rex/RexServer/Versions/Current/Rex Server.app/Contents/MacOS/rex",
	"/Applications/Rex.app/Contents/Helpers/Rex Server.rex/Contents/MacOS/rex",
}

type Rex struct {
	os       oswrap.Os
	shell    shell.Shell
	bin      string
	allHosts bool
	server   string
	hosts    func() []string
	ids      map[string]string
	switches *switchHistory
}

var (
	_ mux.Mux                  = (*Rex)(nil)
	_ mux.ClientSwitcher       = (*Rex)(nil)
	_ mux.SessionKiller        = (*Rex)(nil)
	_ mux.CurrentSessionGetter = (*Rex)(nil)
	_ mux.PaneReader           = (*Rex)(nil)
	_ mux.Splitter             = (*Rex)(nil)
	_ mux.TargetedLister       = (*Rex)(nil)
	_ mux.TargetFocuser        = (*Rex)(nil)
	_ mux.PanePathFollower     = (*Rex)(nil)
	_ mux.StaleSessionOrderer  = (*Rex)(nil)
)

func New(os oswrap.Os, shell shell.Shell, allHosts bool) *Rex {
	r := &Rex{os: os, shell: shell, bin: resolveBin(homeDir(), exec.LookPath), allHosts: allHosts, ids: map[string]string{}}
	r.hosts = sync.OnceValue(r.listHosts)
	return r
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

func (r *Rex) PathFollowsPane() {}

func (r *Rex) SessionOrderMayBeStale() {}

func (r *Rex) run(args ...string) (string, error) {
	return r.shell.CmdCapture(r.bin, r.serverArgs(args)...)
}

func (r *Rex) runOutsidePane(args ...string) (string, error) {
	return r.shell.CmdCapture("env", append([]string{"-u", "REX_BLOCK", r.bin}, r.serverArgs(args)...)...)
}

func (r *Rex) serverArgs(args []string) []string {
	if r.server == "" {
		return args
	}
	return append([]string{"-S", r.server}, args...)
}

func (r *Rex) on(server string) *Rex {
	scoped := *r
	scoped.server = server
	return &scoped
}

func (r *Rex) listHosts() []string {
	if !r.allHosts {
		return nil
	}
	out, err := r.run("--autostart=false", "hosts", "--json")
	if err != nil {
		return nil
	}
	var res struct {
		Hosts []struct {
			Host struct {
				Label string `json:"label"`
			} `json:"host"`
		} `json:"hosts"`
	}
	if json.Unmarshal([]byte(out), &res) != nil {
		return nil
	}
	labels := make([]string, 0, len(res.Hosts))
	for _, h := range res.Hosts {
		if h.Host.Label != "" {
			labels = append(labels, h.Host.Label)
		}
	}
	return labels
}

func (r *Rex) at(target string) (*Rex, string) {
	session, window, hasWindow := strings.Cut(target, ":")
	i := strings.LastIndex(session, hostSep)
	if i < 0 || !slices.Contains(r.hosts(), session[i+len(hostSep):]) {
		return r, target
	}
	scoped := r.on(session[i+len(hostSep):])
	if hasWindow {
		return scoped, session[:i] + ":" + window
	}
	return scoped, session[:i]
}

func (r *Rex) qualify(name string) string {
	if r.server == "" {
		return name
	}
	return name + hostSep + r.server
}

func (r *Rex) allSnapshots() ([]snapshotSession, error) {
	local, err := r.snapshot()
	if err != nil {
		return nil, err
	}
	hosts := r.hosts()
	if len(hosts) == 0 {
		return local.Sessions, nil
	}
	results := make(chan []snapshotSession, len(hosts))
	for _, host := range hosts {
		go func() {
			remote := r.on(host)
			snap, err := remote.snapshot()
			if err != nil {
				results <- nil
				return
			}
			for i := range snap.Sessions {
				snap.Sessions[i].Label = remote.qualify(snap.Sessions[i].Label)
			}
			results <- snap.Sessions
		}()
	}
	all := local.Sessions
	timeout := time.After(remoteTimeout)
	for range hosts {
		select {
		case sessions := <-results:
			all = append(all, sessions...)
		case <-timeout:
			return all, nil
		}
	}
	return all, nil
}

type rexWindow struct {
	ID       string   `json:"window_id"`
	Label    string   `json:"label"`
	BlockIDs []string `json:"block_ids"`
}

type windowList struct {
	ActiveWindowID string      `json:"active_window_id"`
	Windows        []rexWindow `json:"windows"`
}

func (l windowList) toModel() []*model.MuxWindow {
	windows := make([]*model.MuxWindow, 0, len(l.Windows))
	for i, w := range l.Windows {
		windows = append(windows, &model.MuxWindow{
			Name:   w.Label,
			Index:  i + 1,
			Active: w.ID == l.ActiveWindowID,
		})
	}
	return windows
}

type snapshotSession struct {
	windowList
	ID      string     `json:"id"`
	Label   string     `json:"label"`
	Cwd     string     `json:"cwd"`
	BlockID string     `json:"block_id"`
	Rows    int        `json:"rows"`
	ShownAt *time.Time `json:"shown_at"`
}

type snapshot struct {
	Sessions []snapshotSession `json:"sessions"`
}

func (r *Rex) snapshot() (snapshot, error) {
	var snap snapshot
	args := []string{"--autostart=false", "do", "-e", snapshotScript, "--json"}
	if r.server != "" {
		args = append([]string{"--timeout", remoteTimeout.String()}, args...)
	}
	out, err := r.runOutsidePane(args...)
	if err != nil {
		return snap, err
	}
	if err := json.Unmarshal([]byte(out), &snap); err != nil {
		return snap, fmt.Errorf("rex: decoding sessions: %w", err)
	}
	return snap, nil
}

func (r *Rex) ListSessions() ([]*model.MuxSession, error) {
	snaps, err := r.allSnapshots()
	if err != nil {
		return nil, err
	}
	return toMuxSessions(r.switches.apply(snaps)), nil
}

func (r *Rex) ListSessionsFor(target string) ([]*model.MuxSession, error) {
	scoped, _ := r.at(target)
	snap, err := scoped.snapshot()
	if err != nil {
		return nil, err
	}
	for i := range snap.Sessions {
		snap.Sessions[i].Label = scoped.qualify(snap.Sessions[i].Label)
		if _, seen := r.ids[snap.Sessions[i].Label]; !seen {
			r.ids[snap.Sessions[i].Label] = snap.Sessions[i].ID
		}
	}
	return toMuxSessions(r.switches.apply(snap.Sessions)), nil
}

func toMuxSessions(snaps []snapshotSession) []*model.MuxSession {
	sessions := make([]*model.MuxSession, 0, len(snaps))
	for _, s := range snaps {
		sessions = append(sessions, &model.MuxSession{
			ID:           s.ID,
			Name:         s.Label,
			Path:         s.Cwd,
			Windows:      len(s.Windows),
			LastAttached: s.ShownAt,
		})
	}
	slices.SortStableFunc(sessions, func(a, b *model.MuxSession) int {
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
	return sessions
}

func (r *Rex) sessionID(name string) (string, error) {
	if id, ok := r.ids[r.qualify(name)]; ok {
		return id, nil
	}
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
	name, _ := splitTarget(target)
	return name
}

func splitTarget(target string) (string, string) {
	session, window, _ := strings.Cut(target, ":")
	return session, window
}

func (r *Rex) NewSession(sessionName string, startDir string) (string, error) {
	return r.run("session", "new", sessionName, "-c", startDir)
}

func (r *Rex) SendKeys(target string, command string) (string, error) {
	r, target = r.at(target)
	session, window := splitTarget(target)
	args := []string{"send", "-s", session}
	if window != "" {
		args = append(args, "-w", window)
	}
	return r.run(append(args, command+"\n")...)
}

func (r *Rex) IsAttached() bool {
	return r.os.Getenv("REX_BLOCK") != ""
}

func (r *Rex) selectSession(client string, name string) (string, error) {
	scoped, name := r.at(name)
	id, err := scoped.sessionID(sessionName(name))
	if err != nil {
		return "", err
	}
	if client == "" {
		client = r.os.Getenv("SESH_REX_CLIENT")
	}
	if client != "" {
		client = r.clientLabel(client)
	}
	if client == "" && scoped.server != "" {
		if client, err = r.attachedAppLabel(); err != nil {
			return "", err
		}
	}
	if client == "" {
		client = r.localAppID()
	}
	args := []string{"do", "session.select", "session_id=" + id}
	if client != "" {
		args = append([]string{"-C", client}, args...)
	}
	out, err := scoped.run(args...)
	if err == nil {
		r.recordSwitch(id)
	}
	return out, err
}

func (r *Rex) recordSwitch(to string) {
	if r.switches == nil {
		return
	}
	from := ""
	if r.IsAttached() {
		from, _ = r.currentSessionID()
	}
	if err := r.switches.record(from, to); err != nil {
		slog.Debug("rex: could not record session switch", "error", err)
	}
}

type app struct {
	id    string
	label string
	local bool
}

func (r *Rex) apps(session string) ([]app, error) {
	args := []string{"--autostart=false", "client", "ls", "--json"}
	if session != "" {
		args = append(args, "-s", session)
	}
	out, err := r.run(args...)
	if err != nil {
		return nil, err
	}
	var res struct {
		Clients []struct {
			ID   string `json:"client_id"`
			Info *struct {
				Kind  string `json:"kind"`
				Label string `json:"label"`
			} `json:"info"`
			Principal struct {
				Transport string `json:"transport"`
			} `json:"principal"`
		} `json:"clients"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		return nil, fmt.Errorf("rex: decoding clients: %w", err)
	}
	var apps []app
	for _, c := range res.Clients {
		if c.Info != nil && c.Info.Kind == "app" && c.Info.Label != "" {
			apps = append(apps, app{id: c.ID, label: c.Info.Label, local: c.Principal.Transport == "unix"})
		}
	}
	return apps, nil
}

func (r *Rex) clientLabel(id string) string {
	for _, server := range append([]string{""}, r.hosts()...) {
		apps, _ := r.on(server).apps("")
		for _, a := range apps {
			if a.id == id {
				return a.label
			}
		}
	}
	return ""
}

func (r *Rex) attachedAppLabel() (string, error) {
	apps, err := r.apps(r.os.Getenv("REX_BLOCK"))
	if err != nil {
		return "", err
	}
	if len(apps) == 0 {
		return "", errors.New("rex: no Rex app found to show the remote session in")
	}
	return apps[0].label, nil
}

func (r *Rex) localAppID() string {
	apps, err := r.apps("")
	if err != nil || len(apps) < 2 {
		return ""
	}
	for _, a := range apps {
		if a.local {
			return a.id
		}
	}
	return ""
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

func (r *Rex) ListClients() ([]model.MuxClient, error) {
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
	var apps []model.MuxClient
	for _, c := range res.Clients {
		if c.Info != nil && c.Info.Kind == "app" {
			apps = append(apps, model.MuxClient{Name: c.ID})
		}
	}
	return apps, nil
}

func (r *Rex) ResolveClient() string {
	return ""
}

func (r *Rex) CapturePane(targetSession string) (string, error) {
	r, targetSession = r.at(targetSession)
	name := sessionName(targetSession)
	snap, err := r.snapshot()
	if err != nil {
		return "", err
	}
	for _, s := range snap.Sessions {
		if (s.Label == name || s.ID == name) && s.BlockID != "" {
			out, err := r.run("--autostart=false", "capture", "-s", s.ID, "-b", s.BlockID, "--format", "vt")
			if err != nil {
				return "", err
			}
			return expandCursorForward(screenLines(out, s.Rows, 0)), nil
		}
	}
	out, err := r.run("--autostart=false", "capture", "-s", name, "--format", "vt", "--trim")
	return expandCursorForward(out), err
}

var csiSGROrCUF = regexp.MustCompile(`\x1b\[([0-9;:]*)([mC])`)

func expandCursorForward(out string) string {
	var b strings.Builder
	sgr := ""
	last := 0
	for _, m := range csiSGROrCUF.FindAllStringSubmatchIndex(out, -1) {
		b.WriteString(out[last:m[0]])
		last = m[1]
		seq, params := out[m[0]:m[1]], out[m[2]:m[3]]
		if out[m[4]] == 'm' {
			b.WriteString(seq)
			first, rest, _ := strings.Cut(params, ";")
			switch {
			case first != "" && first != "0":
				sgr += seq
			case rest != "":
				sgr = seq
			default:
				sgr = ""
			}
			continue
		}
		n, err := strconv.Atoi(params)
		if err != nil || n < 1 {
			n = 1
		}
		if sgr == "" {
			b.WriteString(strings.Repeat(" ", n))
			continue
		}
		b.WriteString("\x1b[0m" + strings.Repeat(" ", n) + sgr)
	}
	b.WriteString(out[last:])
	return b.String()
}

func screenLines(out string, rows, history int) string {
	lines := strings.Split(out, "\n")
	if keep := rows + history; rows > 0 && len(lines) > keep {
		lines = lines[len(lines)-keep:]
	}
	return strings.Join(lines, "\n")
}

func (r *Rex) RenameSession(target string, newName string) (string, error) {
	r, target = r.at(target)
	return r.run("session", "rename", sessionName(target), newName)
}

func (r *Rex) KillSession(target string) (string, error) {
	r, target = r.at(target)
	return r.run("kill", sessionName(target))
}

func (r *Rex) windows(session string) (windowList, error) {
	var list windowList
	out, err := r.run("--autostart=false", "window", "ls", "-s", session, "--json", "--short=false")
	if err != nil {
		return list, err
	}
	if err := json.Unmarshal([]byte(out), &list); err != nil {
		return list, fmt.Errorf("rex: decoding windows: %w", err)
	}
	return list, nil
}

func (r *Rex) ListWindows(target string) ([]*model.MuxWindow, error) {
	r, target = r.at(target)
	list, err := r.windows(sessionName(target))
	if err != nil {
		return nil, err
	}
	return list.toModel(), nil
}

func (r *Rex) ListAllWindowNames(_ string) (map[string][]string, error) {
	snaps, err := r.allSnapshots()
	if err != nil {
		return nil, err
	}
	names := make(map[string][]string, len(snaps))
	for _, s := range snaps {
		for _, w := range s.Windows {
			names[s.Label] = append(names[s.Label], w.Label)
		}
	}
	return names, nil
}

func (r *Rex) ListAllWindows() (map[string][]model.MuxWindow, error) {
	snaps, err := r.allSnapshots()
	if err != nil {
		return nil, err
	}
	all := make(map[string][]model.MuxWindow, len(snaps))
	for _, s := range snaps {
		for _, w := range s.toModel() {
			all[s.Label] = append(all[s.Label], *w)
		}
	}
	return all, nil
}

func (r *Rex) NewWindowInSession(opts model.MuxWindowOpts) (string, error) {
	r, opts.TargetSession = r.at(opts.TargetSession)
	session := sessionName(opts.TargetSession)
	args := []string{"window", "new", "-s", session, "--json", fmt.Sprintf("--focus=%t", !opts.Background)}
	if opts.StartDir != "" {
		args = append(args, "-c", opts.StartDir)
	}
	if opts.Name != "" {
		args = append(args, opts.Name)
	}
	if opts.Command != "" {
		args = append(args, "--", "sh", "-c", opts.Command)
	}
	out, err := r.run(args...)
	if err != nil {
		return "", err
	}
	var created rexWindow
	if err := json.Unmarshal([]byte(out), &created); err != nil {
		return "", fmt.Errorf("rex: decoding new window: %w", err)
	}
	list, err := r.windows(session)
	if err != nil {
		return "", err
	}
	for i, w := range list.Windows {
		if w.ID == created.ID {
			return fmt.Sprintf("%s:%d", r.qualify(session), i+1), nil
		}
	}
	return fmt.Sprintf("%s:%s", r.qualify(session), created.ID), nil
}

// SplitPane splits SESH_REX_BLOCK, the block a popup was opened from, else
// sesh's own block.
func (r *Rex) SplitPane(opts model.MuxPaneOpts) (string, error) {
	r, _ = r.at(opts.TargetWindow)
	args := []string{"split", "--json"}
	if anchor := cmp.Or(opts.TargetPane, r.os.Getenv("SESH_REX_BLOCK"), r.os.Getenv("REX_BLOCK")); anchor != "" {
		args = append(args, "-b", anchor)
	}
	if opts.StartDir != "" {
		args = append(args, "-c", opts.StartDir)
	}
	if opts.Command != "" {
		args = append(args, "--", "sh", "-c", opts.Command)
	}
	return r.run(args...)
}

func (r *Rex) NextWindowInSession(target string) (string, error) {
	r, target = r.at(target)
	return r.run("window", "focus", "-s", sessionName(target), "next", "--wrap")
}

func (r *Rex) SelectWindow(target string) (string, error) {
	r, target = r.at(target)
	session, window := splitTarget(target)
	return r.run("window", "focus", "-s", session, window)
}

func (r *Rex) currentSessionID() (string, error) {
	out, err := r.run("--autostart=false", "whoami", "--json")
	if err != nil {
		return "", err
	}
	var who struct {
		SessionID string `json:"session_id"`
	}
	if err := json.Unmarshal([]byte(out), &who); err != nil {
		return "", fmt.Errorf("rex: decoding whoami: %w", err)
	}
	if who.SessionID == "" {
		return "", errors.New("rex: not running inside a rex session")
	}
	return who.SessionID, nil
}

func (r *Rex) currentSession() (snapshotSession, error) {
	id, err := r.currentSessionID()
	if err != nil {
		return snapshotSession{}, err
	}
	snap, err := r.snapshot()
	if err != nil {
		return snapshotSession{}, err
	}
	for _, s := range snap.Sessions {
		if s.ID == id {
			return s, nil
		}
	}
	return snapshotSession{}, fmt.Errorf("rex: session %s not found", id)
}

func (r *Rex) CaptureCurrentPane(history int) (string, error) {
	s, err := r.currentSession()
	if err != nil {
		return "", err
	}
	if s.BlockID == "" {
		return "", fmt.Errorf("rex: session %s has no terminal pane", s.Label)
	}
	out, err := r.run("--autostart=false", "capture", "-s", s.ID, "-b", s.BlockID, "--unwrap")
	if err != nil {
		return "", err
	}
	return screenLines(out, s.Rows, history), nil
}

func (r *Rex) CurrentPanePath() (string, error) {
	s, err := r.currentSession()
	if err != nil {
		return "", err
	}
	return s.Cwd, nil
}

func (r *Rex) GetCurrentSession() (string, error) {
	s, err := r.currentSession()
	if err != nil {
		return "", err
	}
	return s.Label, nil
}

func (r *Rex) FocusedSessionPath() (string, error) {
	return r.CurrentPanePath()
}
