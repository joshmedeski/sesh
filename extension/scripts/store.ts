import { setTimeout as sleep } from "node:timers/promises";

type Revision = { state: string; distributionChannels?: { crxVersion?: string }[] };

export type ItemStatus = {
  publishedItemRevisionStatus?: Revision;
  submittedItemRevisionStatus?: Revision;
  lastAsyncUploadState?: string;
};

export type Store = {
  status: () => Promise<ItemStatus>;
  cancel: () => Promise<unknown>;
  upload: (zip: Uint8Array<ArrayBuffer>) => Promise<{ uploadState?: string }>;
  publish: () => Promise<{ state?: string }>;
};

export type Release = {
  version: string;
  zip: Uint8Array<ArrayBuffer>;
  changedSince: (version: string) => boolean;
  pollMs?: number;
};

const ACTIVE_SUBMISSION = new Set(["PENDING_REVIEW", "STAGED"]);
const UPLOAD_IN_PROGRESS = new Set(["UPLOAD_IN_PROGRESS", "IN_PROGRESS"]);
const MAX_POLLS = 60;

export function connect(publisher: string, item: string, token: string, request: typeof fetch = fetch): Store {
  const name = `publishers/${publisher}/items/${item}`;
  const call = async (method: string, path: string, body?: Uint8Array<ArrayBuffer>) => {
    const response = await request(`https://chromewebstore.googleapis.com/${path}`, {
      method,
      headers: { Authorization: `Bearer ${token}` },
      body,
    });
    const text = await response.text();
    if (!response.ok) throw new Error(`${method} ${path.split(":").at(-1)} failed (${response.status}): ${text}`);
    return text ? JSON.parse(text) : {};
  };
  return {
    status: () => call("GET", `v2/${name}:fetchStatus`),
    cancel: () => call("POST", `v2/${name}:cancelSubmission`),
    upload: (zip) => call("POST", `upload/v2/${name}:upload`, zip),
    publish: () => call("POST", `v2/${name}:publish`),
  };
}

const versionOf = (revision?: Revision) => revision?.distributionChannels?.[0]?.crxVersion;

async function finishUpload(store: Store, state: string | undefined, pollMs: number): Promise<void> {
  for (let polls = 0; state && UPLOAD_IN_PROGRESS.has(state) && polls < MAX_POLLS; polls++) {
    await sleep(pollMs);
    state = (await store.status()).lastAsyncUploadState;
  }
  if (state !== "SUCCEEDED") throw new Error(`The upload did not finish: ${state ?? "no upload state"}`);
}

export async function release(store: Store, { version, zip, changedSince, pollMs = 5000 }: Release): Promise<string> {
  const { publishedItemRevisionStatus: published, submittedItemRevisionStatus: submitted } = await store.status();
  const active = submitted && ACTIVE_SUBMISSION.has(submitted.state) ? submitted : undefined;
  const latest = versionOf(active) ?? versionOf(published);

  if (latest === version) return `${version} is already in the store or in review`;
  if (latest && !changedSince(latest)) return `The extension hasn't changed since ${latest}, so there is nothing to submit`;

  if (active) await store.cancel();
  await finishUpload(store, (await store.upload(zip)).uploadState, pollMs);
  const { state } = await store.publish();
  return `Submitted ${version} to the Chrome Web Store (${state ?? "unknown state"})`;
}
