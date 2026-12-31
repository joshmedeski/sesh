import assert from "node:assert/strict";
import { test } from "node:test";
import { extensionId, storeManifest, versionFromTag } from "./manifest.ts";
import { connect, type ItemStatus, release, type Store } from "./store.ts";

const revision = (state: string, crxVersion: string) => ({ state, distributionChannels: [{ crxVersion }] });

function fakeStore(statuses: ItemStatus[], uploadState = "SUCCEEDED") {
  const calls: string[] = [];
  const log = <T>(name: string, result: T) => async () => {
    calls.push(name);
    return result;
  };
  const store: Store = {
    status: async () => (statuses.length > 1 ? statuses.shift() : statuses[0]) ?? {},
    cancel: log("cancel", {}),
    upload: log("upload", { uploadState }),
    publish: log("publish", { state: "PENDING_REVIEW" }),
  };
  return { store, calls };
}

const next = (changed = true) => ({
  version: "2.41.0",
  zip: new Uint8Array(),
  changedSince: () => changed,
  pollMs: 0,
});

test("the store manifest has the release version and no key", () => {
  assert.deepEqual(storeManifest({ name: "sesh", version: "0.1.0", key: "abc" }, "2.41.0"), {
    name: "sesh",
    version: "2.41.0",
  });
});

test("the extension ID comes from the key", () => {
  assert.match(extensionId("AAAA"), /^[a-p]{32}$/);
  assert.notEqual(extensionId("AAAA"), extensionId("AAAB"));
});

test("only stable release tags have a version", () => {
  assert.equal(versionFromTag("v2.41.0"), "2.41.0");
  assert.equal(versionFromTag("v2.41.0-rc.1"), undefined);
  assert.equal(versionFromTag("main"), undefined);
});

test("a changed extension is uploaded and submitted", async () => {
  const { store, calls } = fakeStore([{ publishedItemRevisionStatus: revision("PUBLISHED", "2.40.0") }]);
  assert.match(await release(store, next()), /Submitted 2\.41\.0/);
  assert.deepEqual(calls, ["upload", "publish"]);
});

test("an unchanged extension is left alone", async () => {
  const { store, calls } = fakeStore([{ publishedItemRevisionStatus: revision("PUBLISHED", "2.40.0") }]);
  assert.match(await release(store, next(false)), /hasn't changed since 2\.40\.0/);
  assert.deepEqual(calls, []);
});

test("a rerun does not submit the same version twice", async () => {
  const { store, calls } = fakeStore([{ submittedItemRevisionStatus: revision("PENDING_REVIEW", "2.41.0") }]);
  assert.match(await release(store, next()), /already/);
  assert.deepEqual(calls, []);
});

test("a newer version replaces the one in review", async () => {
  const { store, calls } = fakeStore([
    {
      publishedItemRevisionStatus: revision("PUBLISHED", "2.39.0"),
      submittedItemRevisionStatus: revision("PENDING_REVIEW", "2.40.0"),
    },
  ]);
  await release(store, next());
  assert.deepEqual(calls, ["cancel", "upload", "publish"]);
});

test("changes are measured from the published version after a rejection", async () => {
  const { store } = fakeStore([
    {
      publishedItemRevisionStatus: revision("PUBLISHED", "2.39.0"),
      submittedItemRevisionStatus: revision("REJECTED", "2.40.0"),
    },
  ]);
  const compared: string[] = [];
  await release(store, { ...next(), changedSince: (version) => compared.push(version) > 0 });
  assert.deepEqual(compared, ["2.39.0"]);
});

test("a slow upload is polled until it succeeds", async () => {
  const { store, calls } = fakeStore(
    [{}, { lastAsyncUploadState: "UPLOAD_IN_PROGRESS" }, { lastAsyncUploadState: "SUCCEEDED" }],
    "UPLOAD_IN_PROGRESS",
  );
  await release(store, next());
  assert.deepEqual(calls, ["upload", "publish"]);
});

test("a failed upload is never published", async () => {
  const { store, calls } = fakeStore([{}], "FAILED");
  await assert.rejects(release(store, next()), /FAILED/);
  assert.deepEqual(calls, ["upload"]);
});

test("store errors include the response", async () => {
  const requests: string[] = [];
  const store = connect("pub", "item", "token", async (url, init) => {
    requests.push(`${init?.method} ${url}`);
    return new Response("version too low", { status: 400 });
  });
  await assert.rejects(store.upload(new Uint8Array()), /upload failed \(400\): version too low/);
  assert.deepEqual(requests, ["POST https://chromewebstore.googleapis.com/upload/v2/publishers/pub/items/item:upload"]);
});
