import { execFileSync } from "node:child_process";
import { cpSync, mkdtempSync, readFileSync, readdirSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { type Manifest, storeManifest } from "./manifest.ts";

const root = resolve(import.meta.dirname, "..");
const manifest: Manifest = JSON.parse(readFileSync(join(root, "manifest.json"), "utf8"));
const version = process.argv[2] ?? manifest.version;
const zip = join(root, "dist", "sesh-extension.zip");
const staging = mkdtempSync(join(tmpdir(), "sesh-extension-"));

try {
  for (const file of readdirSync(join(root, "dist")).filter((name) => name.endsWith(".js"))) {
    cpSync(join(root, "dist", file), join(staging, "dist", file));
  }
  cpSync(join(root, "icons"), join(staging, "icons"), { recursive: true });
  writeFileSync(join(staging, "manifest.json"), `${JSON.stringify(storeManifest(manifest, version), null, 2)}\n`);
  rmSync(zip, { force: true });
  execFileSync("zip", ["-qrX", zip, "."], { cwd: staging, stdio: "inherit" });
} finally {
  rmSync(staging, { recursive: true, force: true });
}
console.log(`Packaged sesh extension ${version} in ${zip}`);
