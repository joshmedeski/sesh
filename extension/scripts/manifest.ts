import { createHash } from "node:crypto";

export type Manifest = { version: string; key?: string; [field: string]: unknown };

export function storeManifest({ key: _, ...manifest }: Manifest, version: string): Manifest {
  return { ...manifest, version };
}

export function extensionId(key: string): string {
  const digest = createHash("sha256").update(Buffer.from(key, "base64")).digest("hex").slice(0, 32);
  return [...digest].map((digit) => String.fromCharCode(97 + parseInt(digit, 16))).join("");
}

export function versionFromTag(tag: string): string | undefined {
  return /^v(\d+\.\d+\.\d+)$/.exec(tag)?.[1];
}
