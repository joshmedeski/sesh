type BarReply = import("./protocol.js").Reply;
type BarWorktree = import("./protocol.js").WorktreeStatus;

type BarIcon = "prompt" | "branch" | "folder" | "plus" | "download" | "arc" | "exclamation" | "cross" | "question" | "orbit";

type BarView = {
  tone: "busy" | "opening" | "running" | "ready" | "absent" | "error" | "outdated" | "disconnected";
  icon: BarIcon;
  title?: string;
  detail: string;
  button?: { label: string; shortcut?: string; run: () => void };
};

type BarActions = { open: () => void; retry: () => void; reload: () => void; update: () => void };

type Bar = { host: HTMLElement; render: (view: BarView) => void; toggleDetails: () => void };

const SESH_BAR_STYLES = `
  :host {
    all: initial; position: fixed; bottom: 12px; left: 12px; z-index: 2147483647;
    width: fit-content; max-width: min(640px, calc(100vw - 24px));
    color-scheme: light dark; interpolate-size: allow-keywords;
    --background: light-dark(#ffffff, #151b23);
    --border: light-dark(#d1d9e0, #3d444d);
    --text: light-dark(#1f2328, #f0f6fc);
    --muted: light-dark(#59636e, #9198a1);
    --busy: light-dark(#818b98, #9198a1);
    --running: light-dark(#1a7f37, #3fb950);
    --ready: light-dark(#0969da, #4493f8);
    --absent: light-dark(#bf8700, #d29922);
    --error: light-dark(#cf222e, #f85149);
    --outdated: light-dark(#8250df, #ab7df8);
    --glyph: light-dark(#ffffff, #0d1117);
  }
  .card {
    display: flex; align-items: center; box-sizing: border-box; width: fit-content; max-width: 100%; padding: 7px;
    color: var(--text); border: 1px solid transparent; border-radius: 12px;
    font: 13px/1.45 -apple-system, BlinkMacSystemFont, "Segoe UI", "Noto Sans", sans-serif;
    transition: padding 0.2s ease, background 0.15s ease, border-color 0.15s ease, box-shadow 0.15s ease;
  }
  .card.actionable { cursor: pointer; }
  .icon { position: relative; flex: none; }
  img {
    display: block; width: 32px; height: 32px; border-radius: 8px; box-shadow: 0 0 0 1px var(--border);
    transition: width 0.2s ease, height 0.2s ease;
  }
  .badge {
    position: absolute; right: -6px; bottom: -6px; width: 17px; height: 17px; border-radius: 50%;
    box-shadow: 0 0 0 2px var(--background); color: var(--glyph);
    fill: none; stroke: currentColor; stroke-linecap: round; stroke-linejoin: round;
  }
  .busy { background: var(--busy); }
  .running, .opening { background: var(--running); }
  .ready { background: var(--ready); }
  .absent { background: var(--absent); }
  .outdated { background: var(--outdated); }
  .error, .disconnected { background: var(--error); }
  .details {
    display: flex; align-items: center; gap: 12px; width: 0; min-width: 0; height: 32px; overflow: hidden; opacity: 0;
    transition: width 0.2s ease, height 0.2s ease, margin 0.2s ease, opacity 0.15s ease;
  }
  .card:is(:hover, .expanded, :has(:focus-visible)) {
    padding: 10px; background: var(--background); border-color: var(--border);
    box-shadow: 0 1px 2px light-dark(#1f232814, #01040966), 0 8px 24px light-dark(#424a5333, #010409b3);
  }
  .card:is(:hover, .expanded, :has(:focus-visible)) img { width: 34px; height: 34px; }
  .card:is(:hover, .expanded, :has(:focus-visible)) .details { width: max-content; height: auto; margin-left: 14px; opacity: 1; }
  .opening path { animation: chase 0.9s linear infinite; }
  .track { opacity: 0.35; }
  .sweep { transform-origin: 8px 8px; animation: sweep 0.9s linear infinite; }
  @keyframes sweep { to { transform: rotate(360deg); } }
  @keyframes chase { from { opacity: 1; } to { opacity: 0.15; } }
  .text { min-width: 0; }
  .title, .detail { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .title { font-weight: 600; }
  .detail { color: var(--muted); }
  button {
    display: flex; align-items: center; gap: 8px; flex: none; height: 28px; padding: 0 10px;
    border: 1px solid var(--border); border-radius: 6px; background: light-dark(#f6f8fa, #212830); color: inherit;
    font: inherit; font-weight: 500; white-space: nowrap; cursor: pointer;
  }
  .card:hover button { background: light-dark(#eff2f5, #2a313c); }
  button:focus-visible { outline: 2px solid var(--ready); outline-offset: -2px; }
  kbd { font: 12px/1 ui-monospace, SFMono-Regular, Menlo, Consolas, monospace; color: var(--muted); }
  [hidden] { display: none; }
  @media (prefers-reduced-motion: reduce) {
    .card, img, .details { transition: none; }
    .opening path, .sweep { animation: none; }
  }
`;

const SESH_DISCONNECTED_TITLE = "sesh not connected";
const SESH_ORBIT_DOTS = [[8, 3.6], [11.8, 5.8], [11.8, 10.2], [8, 12.4], [4.2, 10.2], [4.2, 5.8]] as const;
const SESH_ORBIT_STEP_SECONDS = 0.15;

const SESH_SVG_NAMESPACE = "http://www.w3.org/2000/svg";

type BarIconStroke = { path: string; width: number; filled?: boolean; delay?: number; className?: string };

const SESH_ICONS: Record<BarIcon, BarIconStroke[]> = {
  prompt: [{ path: "M4.7 5.2 7.4 8l-2.7 2.8M8.8 11h2.6", width: 1.7 }],
  branch: [
    { path: "M5.6 4.7h.01M5.6 11.3h.01M10.8 5.6h.01", width: 3 },
    { path: "M5.6 5v6M10.8 6c0 2.8-5.2 1.6-5.2 4.6", width: 1.3 },
  ],
  folder: [{ path: "M4 5.2h3l1 1.2h4v4.8H4z", width: 1, filled: true }],
  plus: [{ path: "M8 4.6v6.8M4.6 8h6.8", width: 1.7 }],
  download: [{ path: "M8 4.4v6.8M5 8.4l3 3 3-3", width: 1.7 }],
  arc: [
    { path: "M8 3.8a4.2 4.2 0 1 1 0 8.4a4.2 4.2 0 1 1 0-8.4", width: 1.7, className: "track" },
    { path: "M8 3.8a4.2 4.2 0 0 1 4.2 4.2", width: 1.7, className: "sweep" },
  ],
  exclamation: [
    { path: "M8 4.3v4.2", width: 1.7 },
    { path: "M8 11.4h.01", width: 2.2 },
  ],
  cross: [{ path: "M5.5 5.5l5 5M10.5 5.5l-5 5", width: 1.7 }],
  question: [
    { path: "M6.1 6.1a1.95 1.95 0 1 1 2.9 1.7c-.7.4-1 .8-1 1.4", width: 1.6 },
    { path: "M8 11.7h.01", width: 2.1 },
  ],
  orbit: SESH_ORBIT_DOTS.map(([x, y], index) => ({
    path: `M${x} ${y}h.01`,
    width: 2.4,
    delay: (index - SESH_ORBIT_DOTS.length) * SESH_ORBIT_STEP_SECONDS,
  })),
};

function createSeshIconPaths(icon: BarIcon): SVGPathElement[] {
  return SESH_ICONS[icon].map(({ path, width, filled, delay, className }) => {
    const element = document.createElementNS(SESH_SVG_NAMESPACE, "path");
    element.setAttribute("d", path);
    element.setAttribute("stroke-width", String(width));
    if (filled) element.setAttribute("fill", "currentColor");
    if (className) element.setAttribute("class", className);
    if (delay !== undefined) element.style.animationDelay = `${delay}s`;
    return element;
  });
}

function formatSeshShortcut(shortcut: string): string {
  return shortcut
    .replace(/([⌘⇧⌥⌃])(?=[^+])/g, "$1+")
    .replace(/\+[A-Z]$/, (key) => key.toLowerCase());
}

function createSeshBar(iconUrl: string): Bar {
  const host = document.createElement("div");
  const shadow = host.attachShadow({ mode: "closed" });
  const sheet = new CSSStyleSheet();
  sheet.replaceSync(SESH_BAR_STYLES);
  shadow.adoptedStyleSheets = [sheet];

  const card = document.createElement("div");
  const icon = document.createElement("div");
  const image = document.createElement("img");
  const badge = document.createElementNS(SESH_SVG_NAMESPACE, "svg");
  const details = document.createElement("div");
  const text = document.createElement("div");
  const title = document.createElement("div");
  const detail = document.createElement("div");
  const button = document.createElement("button");
  const label = document.createElement("span");
  const shortcut = document.createElement("kbd");
  card.className = "card";
  card.setAttribute("role", "status");
  icon.className = "icon";
  image.src = iconUrl;
  image.alt = "sesh";
  badge.setAttribute("viewBox", "0 0 16 16");
  badge.setAttribute("aria-hidden", "true");
  details.className = "details";
  text.className = "text";
  title.className = "title";
  detail.className = "detail";
  button.type = "button";
  icon.append(image, badge);
  text.append(title, detail);
  button.append(label, " ", shortcut);
  details.append(text, button);
  card.append(icon, details);
  shadow.append(card);

  let pinned = false;
  let current: BarView = seshLookingView();
  card.onclick = () => current.button?.run();

  function render(view: BarView): void {
    current = view;
    card.classList.toggle("actionable", Boolean(view.button));
    badge.setAttribute("class", `badge ${view.tone}`);
    badge.replaceChildren(...createSeshIconPaths(view.icon));
    title.hidden = !view.title;
    title.textContent = view.title ?? "";
    title.title = view.title ?? "";
    detail.textContent = view.detail;
    detail.title = view.detail;
    button.hidden = !view.button;
    label.textContent = view.button?.label ?? "";
    shortcut.hidden = !view.button?.shortcut;
    shortcut.textContent = formatSeshShortcut(view.button?.shortcut ?? "");
  }

  function toggleDetails(): void {
    pinned = !pinned;
    card.classList.toggle("expanded", pinned);
  }

  return { host, render, toggleDetails };
}

function seshLookingView(): BarView {
  return { tone: "busy", icon: "arc", detail: "Looking for this repo…" };
}

function seshOpeningView(): BarView {
  return { tone: "opening", icon: "orbit", detail: "Opening…" };
}

function seshOrphanedView({ reload }: BarActions): BarView {
  return {
    tone: "disconnected",
    icon: "cross",
    title: SESH_DISCONNECTED_TITLE,
    detail: "The extension was updated. Reload this page.",
    button: { label: "Reload", run: reload },
  };
}

function seshWorktreeView(worktree: BarWorktree, { open }: BarActions, shortcut?: string): BarView {
  const button = { label: worktree.main ? "Open repo" : "Open worktree", shortcut, run: open };
  switch (worktree.state) {
    case "uncloned":
      return { tone: "absent", icon: "download", title: worktree.repo, detail: "No checkout found on this machine" };
    case "missing":
      return { tone: "absent", icon: "plus", title: worktree.repo, detail: "No worktree yet", button: { ...button, label: "Create worktree" } };
    case "idle":
      return { tone: "ready", icon: worktree.main ? "folder" : "branch", title: worktree.path, detail: "Ready to open", button };
    case "running":
      return { tone: "running", icon: "prompt", title: worktree.path, detail: `Session ${worktree.session} is running`, button };
    default:
      return { tone: "outdated", icon: "question", title: "Update the sesh extension", detail: "Your version of sesh is newer than the extension" };
  }
}

function seshReplyView({ connected, response, shortcut }: BarReply, actions: BarActions): BarView {
  if (response.ok && response.worktree) return seshWorktreeView(response.worktree, actions, shortcut);
  const error = response.ok ? "sesh sent no status" : response.error;
  if (error.startsWith("unknown command")) {
    return {
      tone: "outdated",
      icon: "question",
      title: "Update sesh to use this",
      detail: "The extension needs the latest version of sesh",
      button: { label: "How to update", run: actions.update },
    };
  }
  return {
    tone: connected ? "error" : "disconnected",
    icon: connected ? "exclamation" : "cross",
    title: connected ? "Something went wrong" : SESH_DISCONNECTED_TITLE,
    detail: error,
    button: { label: "Retry", run: actions.retry },
  };
}
