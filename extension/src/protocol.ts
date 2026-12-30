export const HOST_NAME = "com.joshmedeski.sesh";

export type Request = { id: string; cmd: "worktree.connect" | "worktree.status"; url: string };

export type WorktreeStatus = {
  state: "uncloned" | "missing" | "idle" | "running";
  repo: string;
  path?: string;
  session?: string;
  main?: boolean;
};

export type Response =
  | { id?: string; ok: true; message?: string; worktree?: WorktreeStatus }
  | { id?: string; ok: false; error: string };

export type Reply = { connected: boolean; response: Response; shortcut?: string };

export type PageMessage = { type: "status" | "connect"; url: string };

export type TabMessage =
  | { type: "toggle-details" }
  | { type: "opening"; url: string }
  | { type: "settled"; url: string; reply: Reply };
