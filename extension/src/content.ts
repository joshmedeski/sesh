type Reply = import("./protocol.js").Reply;
type PageMessage = import("./protocol.js").PageMessage;
type TabMessage = import("./protocol.js").TabMessage;
type WorktreeStatus = import("./protocol.js").WorktreeStatus;

type View = {
  tone: "busy" | "good" | "bad";
  connection: string;
  detail: string;
  button?: { label: string; run: () => void };
};

(() => {
  const STYLES = `
    :host { all: initial; position: fixed; inset: auto 0 0 0; z-index: 2147483647; }
    :host([hidden]) { display: none; }
    footer {
      display: flex; align-items: center; gap: 10px; box-sizing: border-box; height: 40px; padding: 0 16px;
      background: #151b23; color: #f0f6fc; border-top: 1px solid #3d444d;
      font: 13px/1 -apple-system, BlinkMacSystemFont, "Segoe UI", "Noto Sans", sans-serif;
    }
    .dot { flex: none; width: 8px; height: 8px; border-radius: 50%; }
    .busy { background: #9198a1; }
    .good { background: #3fb950; }
    .bad { background: #f85149; }
    .connection { flex: none; font-weight: 600; }
    .detail { flex: 1; min-width: 0; overflow: hidden; line-height: 1.4; text-overflow: ellipsis; white-space: nowrap; color: #9198a1; }
    button {
      flex: none; height: 26px; padding: 0 12px; border: 1px solid #3d444d; border-radius: 6px;
      background: #212830; color: inherit; font: inherit; font-weight: 500; cursor: pointer;
    }
    button:hover { background: #2a313c; }
    button:focus-visible { outline: 2px solid #1f6feb; outline-offset: 1px; }
    button[hidden] { display: none; }
  `;

  const host = document.createElement("div");
  const shadow = host.attachShadow({ mode: "closed" });
  const sheet = new CSSStyleSheet();
  sheet.replaceSync(STYLES);
  shadow.adoptedStyleSheets = [sheet];

  const footer = document.createElement("footer");
  const dot = document.createElement("span");
  const connection = document.createElement("span");
  const detail = document.createElement("span");
  const button = document.createElement("button");
  footer.setAttribute("role", "status");
  connection.className = "connection";
  detail.className = "detail";
  button.type = "button";
  footer.append(dot, connection, detail, button);
  shadow.append(footer);

  let page: string | undefined;
  let lookup = 0;
  let opening = false;

  const NOT_OWNERS = new Set([
    "about", "account", "apps", "codespaces", "collections", "contact", "copilot", "customer-stories", "dashboard",
    "discussions", "enterprise", "enterprises", "events", "explore", "features", "gist", "issues", "login", "logout",
    "marketplace", "mcp", "models", "new", "newsroom", "notifications", "orgs", "organizations", "pricing", "projects",
    "pulls", "readme", "repos", "resources", "search", "security", "sessions", "settings", "signup", "site", "solutions",
    "spark", "sponsors", "stars", "team", "topics", "trending", "users", "watching", "why-github",
  ]);

  function pageOf(url: string): string | undefined {
    const { pathname } = new URL(url);
    const [, owner, repo] = pathname.split("/");
    if (!owner || !repo || NOT_OWNERS.has(owner.toLowerCase())) return undefined;
    return /^\/[^/]+\/[^/]+\/(?:issues|pull)\/\d+(?=\/|$)/.exec(pathname)?.[0] ?? `/${owner}/${repo}`;
  }

  const send = (message: PageMessage) => chrome.runtime.sendMessage<PageMessage, Reply>(message);

  function render(view: View): void {
    dot.className = `dot ${view.tone}`;
    connection.textContent = view.connection;
    detail.textContent = view.detail;
    detail.title = view.detail;
    button.hidden = !view.button;
    button.textContent = view.button?.label ?? "";
    button.onclick = view.button?.run ?? null;
    if (!host.isConnected) document.documentElement.append(host);
  }

  function open(): void {
    send({ type: "connect", url: location.href }).catch(showOrphaned);
  }

  function describe(worktree: WorktreeStatus): Pick<View, "detail" | "button"> {
    const openLabel = worktree.main ? "Open repo" : "Open worktree";
    switch (worktree.state) {
      case "uncloned":
        return { detail: `No checkout of ${worktree.repo} found on this machine` };
      case "missing":
        return { detail: "No worktree yet", button: { label: "Create worktree", run: open } };
      case "idle":
        return { detail: `${worktree.path} · ready to open`, button: { label: openLabel, run: open } };
      case "running":
        return { detail: `${worktree.path} · session ${worktree.session} is running`, button: { label: openLabel, run: open } };
    }
  }

  function showReply({ connected, response }: Reply): void {
    const status = connected
      ? { tone: "good" as const, connection: "sesh connected" }
      : { tone: "bad" as const, connection: "sesh not connected" };
    if (response.ok && response.worktree) {
      render({ ...status, ...describe(response.worktree) });
      return;
    }
    const error = response.ok ? "sesh sent no status" : response.error;
    const outdated = error.startsWith("unknown command");
    render({
      ...status,
      detail: outdated ? "This version of sesh is too old for the extension. Update sesh." : error,
      button: { label: "Retry", run: () => void check(true) },
    });
  }

  function showOrphaned(): void {
    render({
      tone: "bad",
      connection: "sesh not connected",
      detail: "The extension was updated. Reload this page.",
      button: { label: "Reload", run: () => location.reload() },
    });
  }

  async function check(announce: boolean): Promise<void> {
    if (opening) return;
    const current = ++lookup;
    if (announce) render({ tone: "busy", connection: "sesh", detail: "Looking for this repo…" });
    try {
      const reply = await send({ type: "status", url: location.href });
      if (current === lookup) showReply(reply);
    } catch {
      if (current === lookup) showOrphaned();
    }
  }

  function onNavigate(): void {
    const next = pageOf(location.href);
    if (next === page) {
      if (page && !host.isConnected) document.documentElement.append(host);
      return;
    }
    page = next;
    lookup++;
    opening = false;
    if (page) void check(true);
    else host.remove();
  }

  chrome.runtime.onMessage.addListener((message: TabMessage) => {
    if (!page || pageOf(message.url) !== page) return;
    if (message.type === "opening") {
      opening = true;
      lookup++;
      render({ tone: "busy", connection: "sesh", detail: "Opening…" });
      return;
    }
    opening = false;
    if (message.reply.response.ok) void check(false);
    else showReply(message.reply);
  });

  document.addEventListener("visibilitychange", () => {
    if (page && document.visibilityState === "visible") void check(false);
  });
  window.navigation.addEventListener("currententrychange", onNavigate);
  document.addEventListener("turbo:render", onNavigate);
  onNavigate();
})();
