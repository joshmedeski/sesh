// Package herdrapp drives the Herdr desktop app (herdr-app) as a sesh
// multiplexer backend.
//
// A sesh session is a Herdr space and a window is a tab. The app has no
// socket protocol of its own for clients like sesh, so every operation goes
// through its documented CLIs: `herdr-app ls` and `herdr-app do` for the
// window, `hc send` and `hc read` for the terminals that herdr-core runs.
package herdrapp

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/joshmedeski/sesh/v2/model"
	"github.com/joshmedeski/sesh/v2/mux"
	"github.com/joshmedeski/sesh/v2/oswrap"
	"github.com/joshmedeski/sesh/v2/shell"
)

const Name = "herdr-app"

type App struct {
	os    oswrap.Os
	shell shell.Shell
	snap  *listing
}

var (
	_ mux.Mux           = (*App)(nil)
	_ mux.TargetFocuser = (*App)(nil)
)

func NewApp(os oswrap.Os, shell shell.Shell) *App {
	return &App{os: os, shell: shell}
}

type listing struct {
	Spaces []space `json:"spaces"`
}

type space struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Folder string `json:"folder"`
	Active bool   `json:"active"`
	Tabs   []tab  `json:"tabs"`
}

type tab struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	Active    bool       `json:"active"`
	Terminals []terminal `json:"terminals"`
}

type terminal struct {
	Address string `json:"terminal"`
	Pane    string `json:"pane"`
}

func (s space) activeTab() (tab, bool) {
	for _, t := range s.Tabs {
		if t.Active {
			return t, true
		}
	}
	if len(s.Tabs) > 0 {
		return s.Tabs[0], true
	}
	return tab{}, false
}

func (a *App) Name() string { return Name }

func (a *App) IsAttached() bool {
	return a.os.Getenv("HC_TERMINAL_ID") != ""
}

func (a *App) list() (*listing, error) {
	if a.snap != nil {
		return a.snap, nil
	}
	out, err := a.shell.Cmd(Name, "ls")
	if err != nil {
		return nil, fmt.Errorf("herdr-app ls: %w", err)
	}
	var l listing
	if err := json.Unmarshal([]byte(out), &l); err != nil {
		return nil, fmt.Errorf("herdr-app ls: bad response: %w", err)
	}
	a.snap = &l
	return a.snap, nil
}

func (a *App) do(command string, args map[string]any, out any) error {
	body, err := json.Marshal(args)
	if err != nil {
		return err
	}
	raw, runErr := a.shell.CmdCapture(Name, "do", command, string(body))
	a.snap = nil
	var failure struct {
		Error string `json:"error"`
	}
	if json.Unmarshal([]byte(raw), &failure) == nil && failure.Error != "" {
		return fmt.Errorf("herdr-app %s: %s", command, failure.Error)
	}
	if runErr != nil {
		return fmt.Errorf("herdr-app %s: %w", command, runErr)
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal([]byte(raw), out); err != nil {
		return fmt.Errorf("herdr-app %s: decode result: %w", command, err)
	}
	return nil
}

func (a *App) ListSessions() ([]*model.MuxSession, error) {
	l, err := a.list()
	if err != nil {
		return nil, err
	}
	sessions := make([]*model.MuxSession, 0, len(l.Spaces))
	for _, s := range l.Spaces {
		attached := 0
		if s.Active {
			attached = 1
		}
		sessions = append(sessions, &model.MuxSession{
			ID:       s.ID,
			Name:     s.Name,
			Path:     s.Folder,
			Attached: attached,
			Windows:  len(s.Tabs),
		})
	}
	return sessions, nil
}

func (a *App) NewSession(sessionName string, startDir string) (string, error) {
	var result struct {
		Space string `json:"space"`
	}
	args := map[string]any{"name": sessionName, "folder": startDir, "focus": false}
	if err := a.do("space.new", args, &result); err != nil {
		return "", err
	}
	return result.Space, nil
}

func (a *App) RenameSession(target string, newName string) (string, error) {
	s, err := a.resolveSpace(target)
	if err != nil {
		return "", err
	}
	return "", a.do("space.rename", map[string]any{"id": s.ID, "name": newName}, nil)
}

func (a *App) SwitchClient(target string) (string, error) {
	s, err := a.resolveSpace(target)
	if err != nil {
		return "", err
	}
	return "", a.do("space.select", map[string]any{"id": s.ID}, nil)
}

func (a *App) SwitchOrAttach(name string, opts model.ConnectOpts) (string, error) {
	if _, err := a.SwitchClient(name); err != nil {
		return "", fmt.Errorf("failed to switch to herdr-app space: %w", err)
	}
	if !opts.Switch && !a.IsAttached() {
		if _, err := a.shell.Cmd(Name); err != nil {
			return "", fmt.Errorf("failed to raise herdr-app: %w", err)
		}
	}
	return fmt.Sprintf("switching to herdr-app space: %s", name), nil
}

func (a *App) SendKeys(target string, command string) (string, error) {
	address, err := a.resolveTerminal(target)
	if err != nil {
		return "", err
	}
	if _, err := a.shell.Cmd("hc", "send", address, command); err != nil {
		return "", fmt.Errorf("hc send %s: %w", address, err)
	}
	return "", nil
}

func (a *App) CapturePane(target string) (string, error) {
	address, err := a.resolveTerminal(target)
	if err != nil {
		return "", err
	}
	return a.shell.Cmd("hc", "read", address)
}

func (a *App) ListWindows(target string) ([]*model.MuxWindow, error) {
	s, err := a.resolveSpace(target)
	if err != nil {
		return nil, err
	}
	windows := make([]*model.MuxWindow, 0, len(s.Tabs))
	for i, t := range s.Tabs {
		windows = append(windows, &model.MuxWindow{Name: t.Name, Path: s.Folder, Index: i + 1, Active: t.Active})
	}
	return windows, nil
}

func (a *App) ListAllWindowNames(_ string) (map[string][]string, error) {
	l, err := a.list()
	if err != nil {
		return nil, err
	}
	names := make(map[string][]string, len(l.Spaces))
	for _, s := range l.Spaces {
		for _, t := range s.Tabs {
			names[s.Name] = append(names[s.Name], t.Name)
		}
	}
	return names, nil
}

func (a *App) ListAllWindows() (map[string][]model.MuxWindow, error) {
	l, err := a.list()
	if err != nil {
		return nil, err
	}
	all := make(map[string][]model.MuxWindow, len(l.Spaces))
	for _, s := range l.Spaces {
		windows, err := a.ListWindows(s.ID)
		if err != nil {
			return nil, err
		}
		for _, w := range windows {
			all[s.Name] = append(all[s.Name], *w)
		}
	}
	return all, nil
}

func (a *App) NewWindowInSession(opts model.MuxWindowOpts) (string, error) {
	s, err := a.resolveSpace(opts.TargetSession)
	if err != nil {
		return "", err
	}
	args := map[string]any{"space": s.ID, "focus": !opts.Background}
	if opts.StartDir != "" {
		args["folder"] = opts.StartDir
	}
	if opts.Name != "" {
		args["name"] = opts.Name
	}
	var result struct {
		Tab      string `json:"tab"`
		Terminal string `json:"terminal"`
	}
	if err := a.do("tab.new", args, &result); err != nil {
		return "", err
	}
	if opts.Command != "" && result.Terminal != "" {
		if _, err := a.shell.Cmd("hc", "send", result.Terminal, opts.Command); err != nil {
			return "", fmt.Errorf("hc send %s: %w", result.Terminal, err)
		}
	}
	return result.Tab, nil
}

func (a *App) NextWindowInSession(target string) (string, error) {
	s, err := a.resolveSpace(target)
	if err != nil {
		return "", err
	}
	if len(s.Tabs) < 2 {
		return "", nil
	}
	next := s.Tabs[0]
	for i, t := range s.Tabs {
		if t.Active {
			next = s.Tabs[(i+1)%len(s.Tabs)]
			break
		}
	}
	return "", a.do("tab.select", map[string]any{"id": next.ID}, nil)
}

func (a *App) SelectWindow(target string) (string, error) {
	t, err := a.resolveTab(target)
	if err != nil {
		return "", err
	}
	return "", a.do("tab.select", map[string]any{"id": t.ID}, nil)
}

func (a *App) resolveSpace(target string) (space, error) {
	l, err := a.list()
	if err != nil {
		return space{}, err
	}
	for _, s := range l.Spaces {
		if s.ID == target || s.Name == target {
			return s, nil
		}
	}
	prefix := target + model.SessionNameSeparator
	for _, s := range l.Spaces {
		if strings.HasPrefix(s.Name, prefix) {
			return s, nil
		}
	}
	return space{}, fmt.Errorf("herdr-app space %q not found", target)
}

func (a *App) resolveTab(target string) (tab, error) {
	l, err := a.list()
	if err != nil {
		return tab{}, err
	}
	for _, s := range l.Spaces {
		for _, t := range s.Tabs {
			if t.ID == target {
				return t, nil
			}
		}
	}
	sep := strings.LastIndex(target, ":")
	if sep < 0 {
		return tab{}, fmt.Errorf("%q is not a tab target", target)
	}
	number, err := strconv.Atoi(target[sep+1:])
	if err != nil {
		return tab{}, fmt.Errorf("%q is not a tab target", target)
	}
	s, err := a.resolveSpace(target[:sep])
	if err != nil {
		return tab{}, err
	}
	if number < 1 || number > len(s.Tabs) {
		return tab{}, fmt.Errorf("herdr-app tab %d not found in space %q", number, s.Name)
	}
	return s.Tabs[number-1], nil
}

func (a *App) resolveTerminal(target string) (string, error) {
	target = strings.TrimSuffix(target, ":")
	l, err := a.list()
	if err != nil {
		return "", err
	}
	for _, s := range l.Spaces {
		for _, t := range s.Tabs {
			for _, term := range t.Terminals {
				if term.Address == target {
					return target, nil
				}
			}
		}
	}
	var t tab
	if s, err := a.resolveSpace(target); err == nil {
		active, ok := s.activeTab()
		if !ok {
			return "", fmt.Errorf("herdr-app space %q has no tabs", s.Name)
		}
		t = active
	} else if t, err = a.resolveTab(target); err != nil {
		return "", err
	}
	if len(t.Terminals) == 0 {
		return "", fmt.Errorf("herdr-app tab %q has no terminals", t.ID)
	}
	return t.Terminals[0].Address, nil
}
