import {
  HOST_NAME,
  type PageMessage,
  type Reply,
  type Request,
  type TabMessage,
} from "./protocol.js";

const SUCCESS_BADGE_MS = 3000;
const DEFAULT_TITLE = "Open in sesh";

const inFlight = new Set<number>();

async function send(cmd: Request["cmd"], url: string): Promise<Reply> {
  const request: Request = { id: crypto.randomUUID(), cmd, url };
  try {
    return {
      connected: true,
      response: await chrome.runtime.sendNativeMessage(HOST_NAME, request),
    };
  } catch (error) {
    const reason = error instanceof Error ? error.message : String(error);
    return {
      connected: false,
      response: {
        ok: false,
        error: /not found|forbidden/i.test(reason) ? `${reason} Run "sesh browser install".` : reason,
      },
    };
  }
}

async function openShortcut(): Promise<string | undefined> {
  const commands = await chrome.commands.getAll();
  return commands.find(({ name }) => name === "_execute_action")?.shortcut || undefined;
}

async function lookUp(url: string): Promise<Reply> {
  const [reply, shortcut] = await Promise.all([
    send("worktree.status", url),
    openShortcut().catch(() => undefined),
  ]);
  return { ...reply, shortcut };
}

async function showBadge(tabId: number, text: string, color: string, title: string): Promise<void> {
  await Promise.allSettled([
    chrome.action.setBadgeBackgroundColor({ tabId, color }),
    chrome.action.setBadgeText({ tabId, text }),
    chrome.action.setTitle({ tabId, title }),
  ]);
}

async function notifyPage(tabId: number, message: TabMessage): Promise<void> {
  await chrome.tabs.sendMessage(tabId, message).catch(() => undefined);
}

async function openWorktree(tabId: number, url: string): Promise<void> {
  if (inFlight.has(tabId)) return;
  inFlight.add(tabId);
  try {
    void notifyPage(tabId, { type: "opening", url });
    await showBadge(tabId, "…", "#6e7781", "Opening…");
    const reply = await send("worktree.connect", url);
    void notifyPage(tabId, { type: "settled", url, reply });
    if (!reply.response.ok) {
      await showBadge(tabId, "!", "#cf222e", `sesh: ${reply.response.error}`);
      return;
    }
    await showBadge(tabId, "✓", "#1a7f37", DEFAULT_TITLE);
    setTimeout(() => {
      if (!inFlight.has(tabId)) void showBadge(tabId, "", "#1a7f37", DEFAULT_TITLE);
    }, SUCCESS_BADGE_MS);
  } finally {
    inFlight.delete(tabId);
  }
}

async function injectIntoOpenTabs(): Promise<void> {
  for (const { matches, js } of chrome.runtime.getManifest().content_scripts ?? []) {
    if (!matches || !js) continue;
    const tabs = await chrome.tabs.query({ url: matches, discarded: false });
    await Promise.allSettled(
      tabs.map(async ({ id }) => {
        if (id !== undefined) await chrome.scripting.executeScript({ target: { tabId: id }, files: js });
      }),
    );
  }
}

chrome.runtime.onInstalled.addListener(({ reason }) => {
  if (reason === "install" || reason === "update") void injectIntoOpenTabs();
});

chrome.action.onClicked.addListener((tab) => {
  if (tab.id !== undefined) void openWorktree(tab.id, tab.url ?? "");
});

chrome.commands.onCommand.addListener((command, tab) => {
  if (command === "toggle-details" && tab?.id !== undefined) void notifyPage(tab.id, { type: "toggle-details" });
});

chrome.runtime.onMessage.addListener((message: PageMessage, sender, reply: (reply: Reply) => void) => {
  if (message.type === "status") {
    void lookUp(message.url).then(reply);
    return true;
  }
  if (sender.tab?.id !== undefined) void openWorktree(sender.tab.id, message.url);
  return false;
});
