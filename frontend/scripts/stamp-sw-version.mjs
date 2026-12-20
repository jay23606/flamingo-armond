import { createHash } from "node:crypto";
import { readFileSync, writeFileSync } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

// The script can run from either the repository root or frontend/.
const scriptDir = path.dirname(fileURLToPath(import.meta.url));
const frontendRoot = path.resolve(scriptDir, "..");

const templatePath = path.join(frontendRoot, "sw-template.js");
const outputPath = path.join(frontendRoot, "public", "sw.js");

// Hashing the unstamped template keeps the cache name stable across builds with identical inputs.
const hashInputs = [
  templatePath,
  path.join(frontendRoot, "public", "offline.html"),
  path.join(frontendRoot, "public", "icon-192.png"),
  path.join(frontendRoot, "public", "icon-512.png"),
];

const hash = createHash("sha256");
for (const file of hashInputs) {
  hash.update(readFileSync(file));
}
const version = hash.digest("hex").slice(0, 8);

const template = readFileSync(templatePath, "utf8");
const stamped = template.replaceAll("__SW_VERSION__", version);
writeFileSync(outputPath, stamped);

console.log(`stamped public/sw.js (SW_VERSION=${version})`);
