type Reply = import("./protocol.js").Reply;
type PageMessage = import("./protocol.js").PageMessage;
type TabMessage = import("./protocol.js").TabMessage;

const UPDATE_GUIDE = "https://www.joshmedeski.com/projects/sesh/installation/#update-sesh";

const REFRESH_DELAY_MS = 50;
const REPLACED_EVENT = "sesh:replaced";

(() => {
  document.dispatchEvent(new Event(REPLACED_EVENT));
  const replaced = new AbortController();
  const { signal } = replaced;
  const bar = createSeshBar(chrome.runtime.getURL("icons/128.png"));
  const actions: BarActions = {
    open: () => void send({ type: "connect", url: location.href }).catch(showOrphaned),
    retry: () => void check(true),
    reload: () => location.reload(),
    update: () => void window.open(UPDATE_GUIDE, "_blank", "noopener"),
  };

  let page: string | undefined;
  let lookup = 0;
  let opening = false;
  let refreshTimer: number | undefined;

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

  function render(view: BarView): void {
    bar.render(view);
    if (!bar.host.isConnected) document.documentElement.append(bar.host);
  }

  const showReply = (reply: Reply) => render(seshReplyView(reply, actions));
  const showOrphaned = () => render(seshOrphanedView(actions));

  async function check(announce: boolean): Promise<void> {
    if (opening) return;
    const current = ++lookup;
    if (announce) render(seshLookingView());
    try {
      const reply = await send({ type: "status", url: location.href });
      if (current === lookup) showReply(reply);
    } catch {
      if (current === lookup) showOrphaned();
    }
  }

  function refresh(): void {
    window.clearTimeout(refreshTimer);
    refreshTimer = window.setTimeout(() => {
      if (page && document.visibilityState === "visible") void check(false);
    }, REFRESH_DELAY_MS);
  }

  function onNavigate(): void {
    const next = pageOf(location.href);
    if (next === page) {
      if (page && !bar.host.isConnected) document.documentElement.append(bar.host);
      return;
    }
    page = next;
    lookup++;
    opening = false;
    if (page) void check(true);
    else bar.host.remove();
  }

  chrome.runtime.onMessage.addListener((message: TabMessage) => {
    if (message.type === "toggle-details") {
      bar.toggleDetails();
      return;
    }
    if (!page || pageOf(message.url) !== page) return;
    if (message.type === "opening") {
      opening = true;
      lookup++;
      render(seshOpeningView());
      return;
    }
    opening = false;
    if (message.reply.response.ok) void check(false);
    else showReply(message.reply);
  });

  function retire(): void {
    replaced.abort();
    window.clearTimeout(refreshTimer);
    lookup++;
    page = undefined;
    bar.host.remove();
  }

  document.addEventListener(REPLACED_EVENT, retire, { signal });
  document.addEventListener("visibilitychange", refresh, { signal });
  window.addEventListener("focus", refresh, { signal });
  window.navigation.addEventListener("currententrychange", onNavigate, { signal });
  document.addEventListener("turbo:render", onNavigate, { signal });
  onNavigate();
})();
