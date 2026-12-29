import { HOST_NAME, type Request, type Response } from "./protocol.js";

const SUCCESS_BADGE_MS = 3000;
const DEFAULT_TITLE = "Open worktree in sesh";

const inFlight = new Set<number>();

async function send(request: Request): Promise<Response> {
  try {
    const response: Response = await chrome.runtime.sendNativeMessage(HOST_NAME, request);
    return response;
  } catch (error) {
    const reason = error instanceof Error ? error.message : String(error);
    return {
      ok: false,
      error: /not found|forbidden/i.test(reason) ? `${reason} Run "sesh browser install".` : reason,
    };
  }
}

async function showBadge(tabId: number, text: string, color: string, title: string): Promise<void> {
  await Promise.allSettled([
    chrome.action.setBadgeBackgroundColor({ tabId, color }),
    chrome.action.setBadgeText({ tabId, text }),
    chrome.action.setTitle({ tabId, title }),
  ]);
}

async function openWorktree(tabId: number, url: string): Promise<void> {
  if (inFlight.has(tabId)) return;
  inFlight.add(tabId);
  try {
    await showBadge(tabId, "…", "#6e7781", "Opening worktree…");
    const response = await send({ id: crypto.randomUUID(), cmd: "worktree.connect", url });
    if (!response.ok) {
      await showBadge(tabId, "!", "#cf222e", `sesh: ${response.error}`);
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

chrome.action.onClicked.addListener((tab) => {
  if (tab.id !== undefined) void openWorktree(tab.id, tab.url ?? "");
});
