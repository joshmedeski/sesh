import { spawnSync } from "node:child_process";
import { appendFileSync, readFileSync } from "node:fs";
import { join, resolve } from "node:path";
import { extensionId, type Manifest, versionFromTag } from "./manifest.ts";
import { connect, release } from "./store.ts";

const SHIPPED = ["manifest.json", "tsconfig.json", "src", "icons"];

const root = resolve(import.meta.dirname, "..");

function required(name: string): string {
  const value = process.env[name];
  if (!value) throw new Error(`${name} is not set`);
  return value;
}

function git(...args: string[]): number | null {
  return spawnSync("git", args, { cwd: root, stdio: ["ignore", "ignore", "inherit"] }).status;
}

function changedSince(version: string): boolean {
  const tag = `refs/tags/v${version}`;
  if (git("rev-parse", "--verify", "--quiet", tag) !== 0) return true;
  const status = git("diff", "--quiet", tag, "HEAD", "--", ...SHIPPED);
  if (status !== 0 && status !== 1) throw new Error(`git diff against ${tag} failed`);
  return status === 1;
}

const tag = required("GITHUB_REF_NAME");
const version = versionFromTag(tag);
if (!version) throw new Error(`${tag} is not a release tag like v1.2.3`);

const { key }: Manifest = JSON.parse(readFileSync(join(root, "manifest.json"), "utf8"));
if (!key) throw new Error("manifest.json has no key, so the store item is unknown");

const store = connect(required("CWS_PUBLISHER_ID"), extensionId(key), required("CWS_ACCESS_TOKEN"));
const zip = new Uint8Array(readFileSync(join(root, "dist", "sesh-extension.zip")));
const outcome = await release(store, { version, zip, changedSince });
console.log(outcome);
if (process.env.GITHUB_STEP_SUMMARY) appendFileSync(process.env.GITHUB_STEP_SUMMARY, `${outcome}\n`);
