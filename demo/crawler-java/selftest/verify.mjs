// verify.mjs — checks the TeaVM build (target/teaj/crawler.js) against the
// JVM-generated golden expected.json, byte-for-byte on the JSON payload.
// Usage: node verify.mjs [path/to/crawler.js]
import { readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import path from "node:path";

const here = path.dirname(fileURLToPath(import.meta.url));
const jsPath = process.argv[2] ?? path.join(here, "..", "target", "javascript", "crawler.js");
const expected = JSON.parse(readFileSync(path.join(here, "expected.json"), "utf8"));

// the TeaVM bundle is a UMD script that binds exports to `self` (browser global);
// define it for node so the factory attaches onto the real globalThis
globalThis.self ??= globalThis;

// the TeaVM bundle defines globalThis.main (Java entry); invoking it installs netlabsJava
(0, eval)(readFileSync(jsPath, "utf8"));
if (typeof globalThis.main === "function") {
  globalThis.main();
}
if (!globalThis.netlabsJava || typeof globalThis.netlabsJava.parse !== "function") {
  console.error("netlabsJava.parse missing — TeaVM bundle did not bind");
  process.exit(1);
}

let fails = 0;
for (const tc of expected) {
  const got = globalThis.netlabsJava.parse(tc.base, tc.html ?? readFileSync(path.join(here, "fixtures", tc.fixture), "utf8"));
  // expected.json stores the golden as a parsed JSON node; canonicalize before compare
  const want = JSON.stringify(tc.out);
  if (got !== want) {
    fails++;
    console.error(`FAIL ${tc.fixture}\n  want ${want}\n  got  ${got}`);
  } else {
    console.log(`PASS ${tc.fixture} (${got.length} bytes)`);
  }
}
console.log(fails === 0 ? `ALL PASS (${expected.length})` : `${fails} FAIL`);
process.exit(fails === 0 ? 0 : 1);
