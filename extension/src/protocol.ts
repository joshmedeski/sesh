export const HOST_NAME = "com.joshmedeski.sesh";

export type Request = { id: string; cmd: "worktree.connect"; url: string };

export type Response =
  | { id?: string; ok: true; message?: string }
  | { id?: string; ok: false; error: string };
