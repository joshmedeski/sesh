type BarReply = import("./protocol.js").Reply;
type BarWorktree = import("./protocol.js").WorktreeStatus;

type BarView = {
  tone: "busy" | "opening" | "running" | "ready" | "absent" | "error" | "disconnected";
  title?: string;
  detail: string;
  button?: { label: string; shortcut?: string; run: () => void };
};

type BarActions = { open: () => void; retry: () => void; reload: () => void };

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
  .dot { position: absolute; right: -4px; bottom: -4px; width: 9px; height: 9px; border-radius: 50%; box-shadow: 0 0 0 2px var(--background); }
  .busy { background: var(--busy); }
  .running { background: var(--running); }
  .ready { background: var(--ready); }
  .absent { background: var(--absent); }
  .error { background: var(--error); }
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
  .spinner { flex: none; width: 20px; height: 20px; margin: 0 -6px 0 -4px; fill: var(--running); }
  .spinner circle { animation: chase 0.9s linear infinite; }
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
    .spinner circle { animation: none; }
  }
`;

const SESH_DISCONNECTED_TITLE = "🚫 sesh not connected";
const SESH_SPINNER_DOTS = [[5, 3], [11, 3], [11, 8], [11, 13], [5, 13], [5, 8]] as const;
const SESH_SPINNER_STEP_SECONDS = 0.15;

function createSeshSpinner(): SVGSVGElement {
  const namespace = "http://www.w3.org/2000/svg";
  const spinner = document.createElementNS(namespace, "svg");
  spinner.setAttribute("class", "spinner");
  spinner.setAttribute("viewBox", "0 0 16 16");
  spinner.setAttribute("aria-hidden", "true");
  SESH_SPINNER_DOTS.forEach(([x, y], index) => {
    const dot = document.createElementNS(namespace, "circle");
    dot.setAttribute("cx", String(x));
    dot.setAttribute("cy", String(y));
    dot.setAttribute("r", "1.7");
    dot.style.animationDelay = `${(index - SESH_SPINNER_DOTS.length) * SESH_SPINNER_STEP_SECONDS}s`;
    spinner.append(dot);
  });
  return spinner;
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
  const dot = document.createElement("span");
  const details = document.createElement("div");
  const spinner = createSeshSpinner();
  const text = document.createElement("div");
  const title = document.createElement("div");
  const detail = document.createElement("div");
  const button = document.createElement("button");
  const label = document.createElement("span");
  const shortcut = document.createElement("kbd");
  card.setAttribute("role", "status");
  icon.className = "icon";
  image.src = iconUrl;
  image.alt = "sesh";
  details.className = "details";
  text.className = "text";
  title.className = "title";
  detail.className = "detail";
  button.type = "button";
  icon.append(image, dot);
  text.append(title, detail);
  button.append(label, " ", shortcut);
  details.append(spinner, text, button);
  card.append(icon, details);
  shadow.append(card);

  let pinned = false;
  let current: BarView = seshLookingView();
  card.onclick = () => current.button?.run();

  function updateExpanded(): void {
    card.classList.toggle("expanded", pinned || ["opening", "error", "disconnected"].includes(current.tone));
  }

  function render(view: BarView): void {
    current = view;
    const opening = view.tone === "opening";
    card.className = view.button ? "card actionable" : "card";
    dot.className = `dot ${view.tone}`;
    dot.hidden = opening || view.tone === "disconnected";
    spinner.toggleAttribute("hidden", !opening);
    title.hidden = !view.title;
    title.textContent = view.title ?? "";
    title.title = view.title ?? "";
    detail.textContent = view.detail;
    detail.title = view.detail;
    button.hidden = !view.button;
    label.textContent = view.button?.label ?? "";
    shortcut.hidden = !view.button?.shortcut;
    shortcut.textContent = formatSeshShortcut(view.button?.shortcut ?? "");
    updateExpanded();
  }

  function toggleDetails(): void {
    pinned = !pinned;
    updateExpanded();
  }

  return { host, render, toggleDetails };
}

function seshLookingView(): BarView {
  return { tone: "busy", detail: "Looking for this repo…" };
}

function seshOpeningView(): BarView {
  return { tone: "opening", detail: "Opening…" };
}

function seshOrphanedView({ reload }: BarActions): BarView {
  return {
    tone: "disconnected",
    title: SESH_DISCONNECTED_TITLE,
    detail: "The extension was updated. Reload this page.",
    button: { label: "Reload", run: reload },
  };
}

function seshWorktreeView(worktree: BarWorktree, { open }: BarActions, shortcut?: string): BarView {
  const button = { label: worktree.main ? "Open repo" : "Open worktree", shortcut, run: open };
  switch (worktree.state) {
    case "uncloned":
      return { tone: "absent", title: worktree.repo, detail: "No checkout found on this machine" };
    case "missing":
      return { tone: "absent", title: worktree.repo, detail: "No worktree yet", button: { ...button, label: "Create worktree" } };
    case "idle":
      return { tone: "ready", title: worktree.path, detail: "Ready to open", button };
    case "running":
      return { tone: "running", title: worktree.path, detail: `Session ${worktree.session} is running`, button };
  }
}

function seshReplyView({ connected, response, shortcut }: BarReply, actions: BarActions): BarView {
  if (response.ok && response.worktree) return seshWorktreeView(response.worktree, actions, shortcut);
  const error = response.ok ? "sesh sent no status" : response.error;
  const outdated = error.startsWith("unknown command");
  return {
    tone: connected ? "error" : "disconnected",
    title: connected ? "Something went wrong" : SESH_DISCONNECTED_TITLE,
    detail: outdated ? "This version of sesh is too old for the extension. Update sesh." : error,
    button: { label: "Retry", run: actions.retry },
  };
}
