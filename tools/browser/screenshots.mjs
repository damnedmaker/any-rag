// Takes the pictures of the web UI (PNG) and of the CLI and MCP steps (SVG
// with the same text as .txt) into dist/web-screenshots (what CI uploads) and
// docs/images (what is committed), from a throwaway demo
// on loopback: invented documents of a small web shop (graph-large.png: this
// repository's own public docs), empty HOME and data dir, no ANY_* settings from
// outside, no tokens. ANY_DOCS_DENYLIST may name a file of words that must not
// be pictured, one per line.
import { chromium } from "playwright-core";
import { execFileSync, spawn } from "node:child_process";
import { randomBytes } from "node:crypto";
import { mkdirSync, mkdtempSync, readFileSync, rmSync, symlinkSync, writeFileSync } from "node:fs";
import { createServer } from "node:http";
import net from "node:net";
import os from "node:os";
import path from "node:path";

const bin = process.env.SERVER_BIN;
if (!bin) throw new Error("SERVER_BIN is not set");
const root = path.resolve(import.meta.dirname, "../..");
const outs = [path.join(root, "dist", "web-screenshots"), path.join(root, "docs", "images")];
// The names check-docs.sh holds docs/images against.
const names = readFileSync(path.join(import.meta.dirname, "pictures.txt"), "utf8").trim().split(/\r?\n/);
rmSync(outs[0], { recursive: true, force: true });

let deny = [];
if (process.env.ANY_DOCS_DENYLIST) {
  const list = readFileSync(path.resolve(root, process.env.ANY_DOCS_DENYLIST), "utf8");
  deny = list.split(/\r?\n/).map((w) => w.trim().toLowerCase()).filter(Boolean);
  if (!deny.length) throw new Error("ANY_DOCS_DENYLIST is empty");
} else {
  console.log("screenshots: ANY_DOCS_DENYLIST not set, word check skipped");
}
// The word stays out of the message: the log may be public.
const checkWords = (name, text) => {
  if (deny.some((w) => text.toLowerCase().includes(w))) throw new Error(`a denied word is on ${name}`);
};

// Verified model files may be reused across runs (CI caches them).
const models = path.join(process.env.XDG_CACHE_HOME || path.join(os.homedir(), ".cache"), "any-rag", "models");
const dir = mkdtempSync(path.join(os.tmpdir(), "any-rag-shots-"));
const home = path.join(dir, "home");
const demo = path.join(home, "shop");
mkdirSync(path.join(demo, ".any-rag"), { recursive: true });
mkdirSync(path.join(dir, "bin"));
symlinkSync(path.resolve(bin), path.join(dir, "bin", "any-rag"));
writeFileSync(path.join(demo, ".any-rag", "config.yaml"), `database:
  driver: sqlite
  url: file:${path.join(dir, "data.db")}
models:
  cache_dir: ${models}
embedders:
  minilm:
    kind: local
    model: sentence-transformers/all-MiniLM-L6-v2
collections:
  - name: help
    embedder: minilm
  - name: handbook
    embedder: minilm
access:
  rules:
    - {collection: "*", path: "**", read: [users], write: [users]}
`);
const env = { PATH: `${path.join(dir, "bin")}${path.delimiter}${process.env.PATH}`, HOME: home, LANG: "C.UTF-8" };
const run = (command, cwd = demo) =>
  execFileSync("bash", ["-e", "-o", "pipefail", "-c", command], { env, cwd, encoding: "utf8", stdio: ["ignore", "pipe", "inherit"] }).trimEnd();

const documents = {
  "help/returns.md": `# Returns

## How to return an order

Ask for a return within 30 days of delivery. Print the label from your order page and drop the parcel at any pickup point.

## Refunds

The refund goes back to the card you paid with, within five working days after the parcel arrives. Shipping costs are not refunded.
`,
  "help/shipping.md": `# Shipping

## Delivery times

Orders placed before noon leave the same day and arrive in one to three working days.

## Shipping cost

Shipping is free for orders over 50 euro. Below that it costs 4 euro.
`,
  "help/payments.md": `# Payments

## Cards

We accept debit and credit cards. The shop never stores card numbers.

## Gift cards

A gift card can pay for the whole order or a part of it. A refund of such an order goes back to the card.
`,
  "handbook/packing.md": `# Packing orders

Check the order slip, wrap fragile items twice and add the return label. The customer rules are on the returns page.
`,
  "handbook/support.md": `# Customer support

Answer within one working day. For a late parcel, check the delivery times first, then ask the carrier.
`,
};
for (const [name, text] of Object.entries(documents)) {
  mkdirSync(path.dirname(path.join(demo, name)), { recursive: true });
  writeFileSync(path.join(demo, name), text);
}

// name and command, shown as typed; the picture is the command and what it prints.
const request = (id, method, params) => JSON.stringify({ jsonrpc: "2.0", id, method, params });
const terminals = [
  ["cli-ingest", "any-rag ingest help --collection help"],
  ["cli-search", 'any-rag search "when do I get my money back" --collection help --k 3'],
  ["cli-link", [
    "any-rag link help/returns.md help/shipping.md",
    "any-rag link help/payments.md help/returns.md --relation see_also",
    "any-rag link handbook/packing.md help/returns.md --relation builds_on",
    "any-rag link handbook/support.md help/shipping.md --relation builds_on",
  ].join("\n")],
  ["cli-links", "any-rag links help/returns.md"],
  ["cli-graph", "any-rag graph"],
  ["mcp-search", [
    "printf '%s\\n' \\",
    `  '${request(1, "initialize", { protocolVersion: "2025-06-18", capabilities: {}, clientInfo: { name: "demo", version: "0" } })}' \\`,
    `  '${JSON.stringify({ jsonrpc: "2.0", method: "notifications/initialized" })}' \\`,
    `  '${request(2, "tools/call", { name: "search", arguments: { query: "free delivery", collections: ["help"] } })}' |`,
    `  any-rag mcp 2>/dev/null |`,
    `  jq -r 'select(.id == 2).result.structuredContent.hits[] | "\\(.collection)/\\(.path)\\t\\(.heading_path)"'`,
  ].join("\n")],
];

function svg(command, output) {
  const lines = [...`$ ${command}`.split("\n"), ...output.replaceAll("\t", "    ").split("\n")];
  const typed = command.split("\n").length;
  const escape = (s) => s.replaceAll("&", "&amp;").replaceAll("<", "&lt;").replaceAll(">", "&gt;");
  const width = Math.max(...lines.map((l) => l.length)) * 9 + 32;
  return `<svg xmlns="http://www.w3.org/2000/svg" width="${width}" height="${lines.length * 20 + 24}" font-family="ui-monospace, Menlo, Consolas, monospace" font-size="14">
<rect width="100%" height="100%" rx="8" fill="#0a0f10"/>
${lines.map((l, i) => `<text x="16" y="${30 + i * 20}" fill="${i < typed ? "#9ccfd6" : "#dde7e9"}" xml:space="preserve">${escape(l)}</text>`).join("\n")}
</svg>
`;
}

// A PNG chunk other than these could carry metadata (text, time, EXIF).
function checkChunks(name, png) {
  for (let at = 8; at < png.length; at += 12 + png.readUInt32BE(at)) {
    const type = png.toString("latin1", at + 4, at + 8);
    if (!["IHDR", "PLTE", "IDAT", "IEND", "sRGB", "gAMA", "sBIT"].includes(type)) throw new Error(`${name} has a ${type} chunk`);
  }
}

const files = [];
const keep = (name, data, max = 300_000) => {
  if (data.length > max) throw new Error(`${name} is ${data.length} bytes, over ${max / 1000} kB`);
  files.push([name, data]);
};

// Step 5 (sync) and step 6 (logins) of the path need a server of their own: each
// gets a `serve` on loopback with its own database.
const servers = [];
async function serve(port, args, extra = {}) {
  const p = spawn(path.join(dir, "bin", "any-rag"), ["serve", "--listen", `127.0.0.1:${port}`, ...args],
    { env: { ...env, ANY_RAG_VIEWS__LISTEN: "127.0.0.1:0", ...extra }, cwd: demo, stdio: ["ignore", "ignore", "inherit"] });
  servers.push(p);
  for (let i = 0; ; i++) {
    if (p.exitCode !== null || i === 300) throw new Error(`serve on ${port} not ready`);
    try { if ((await fetch(`http://127.0.0.1:${port}/readyz`)).ok) return p; } catch { /* not yet */ }
    await new Promise((r) => setTimeout(r, 100));
  }
}

function terminal(name, command) {
  const output = run(command);
  if (!output) throw new Error(`${name} printed nothing`);
  const text = `$ ${command}\n${output}\n`;
  checkWords(name, text);
  keep(`${name}.svg`, Buffer.from(svg(command, output)));
  keep(`${name}.txt`, Buffer.from(text));
}

async function syncShot() {
  const server = path.join(dir, "server.yaml");
  writeFileSync(server, readFileSync(path.join(demo, ".any-rag", "config.yaml"), "utf8")
    .replace(path.join(dir, "data.db"), path.join(dir, "server.db")) + "server:\n  roles: [api, worker]\n");
  await serve(7979, ["--config", server]);
  const push = "any-rag push --collection help --remote http://127.0.0.1:7979";
  run(push);
  // The same document is edited on the server and here.
  for (const [where, config, line] of [["edited", ` --config ${server}`, "Edited on the server."], ["help", "", "Edited on the laptop."]]) {
    mkdirSync(path.join(demo, where), { recursive: true });
    writeFileSync(path.join(demo, where, "shipping.md"), `${documents["help/shipping.md"]}\n${line}\n`);
    run(`any-rag${config} ingest ${where} --collection help`);
  }
  terminal("cli-sync", [
    `${push} || echo "exit status $?"`,
    `${push} --force`,
  ].join("\n"));
}

// A stand-in for the identity provider: any-rag reads only its discovery
// document at start. No token is issued.
async function oidcShot() {
  const issuer = "http://127.0.0.1:7980";
  const stub = createServer((req, res) => {
    res.setHeader("Content-Type", "application/json");
    res.end(JSON.stringify(req.url === "/jwks.json" ? { keys: [] } : {
      issuer, jwks_uri: `${issuer}/jwks.json`, authorization_endpoint: `${issuer}/auth`,
      token_endpoint: `${issuer}/token`, id_token_signing_alg_values_supported: ["RS256"],
    }));
  });
  await new Promise((r) => stub.listen(7980, "127.0.0.1", r));
  try {
    await serve(7981, [], {
      ANY_RAG_DATABASE__URL: `file:${path.join(dir, "oidc.db")}`,
      ANY_RAG_AUTH__OIDC__ISSUER: issuer,
      ANY_RAG_AUTH__OIDC__AUDIENCE: "any-rag",
      ANY_RAG_AUTH__OIDC__CLIENT_ID: "any-rag",
      ANY_RAG_SERVER__PUBLIC_URL: "http://127.0.0.1:7981",
      ANY_RAG_UI__SESSION_KEY: randomBytes(32).toString("base64"),
    });
    terminal("cli-oidc", [
      "curl -s -i http://127.0.0.1:7981/api/v1/collections | grep -iE '^(HTTP|WWW-Authenticate)' | tr -d '\\r'",
      "curl -s http://127.0.0.1:7981/.well-known/oauth-protected-resource | jq .",
    ].join("\n"));
  } finally {
    stub.close();
  }
}

// name, route, and an element that shows the page has its content.
const shots = [
  ["search", "/search?q=refund+after+the+parcel+arrives", ".hit"],
  ["collections", "/collections", "tbody tr"],
  ["document", "/documents/help/returns.md", "pre.src"],
  ["graph", "/graph", "#gstat:not(:empty)"], // set in the task that lays out the graph
  ["jobs", "/jobs", "tbody tr"],
];

// graph-large.png: this repository's public docs and release notes in a
// database of their own, a collection per folder, their Markdown links as links.
// Releases stop at v0.32.0, so that new ones do not grow the picture past its limit.
const large = path.join(home, "large");
function seedLarge() {
  const add = (file, text) => {
    mkdirSync(path.dirname(path.join(large, file)), { recursive: true });
    writeFileSync(path.join(large, file), text);
  };
  const at = new Map(); // repository path -> collection/path
  for (const file of execFileSync("git", ["ls-files", "README.md", "docs/*.md"], { cwd: root, encoding: "utf8" }).trim().split("\n")) {
    const folder = path.posix.dirname(file);
    const collection = folder === "docs/reference/cli" ? "cli" : /^docs\/(quickstart|guides|running|reference)$/.exec(folder)?.[1] ?? "overview";
    const name = file.endsWith("README.md") ? `${folder === "." ? "any-rag" : path.posix.basename(folder)}.md` : path.posix.basename(file);
    at.set(file, `${collection}/${name}`);
    add(`${collection}/${name}`, readFileSync(path.join(root, file), "utf8"));
  }
  const links = new Set();
  for (const [file, from] of at) {
    for (const [, target] of readFileSync(path.join(root, file), "utf8").matchAll(/\]\(([^)#\s]+\.md)(?:#[^)]*)?\)/g)) {
      const to = at.get(path.posix.join(path.posix.dirname(file), target));
      if (to && to !== from) links.add(`${from} ${to}`);
    }
  }
  let newer;
  for (const section of readFileSync(path.join(root, "CHANGELOG.md"), "utf8").split(/^(?=## v)/m).slice(1)) {
    const version = section.split(/\s+/)[1];
    if (version.localeCompare("v0.32.0", "en", { numeric: true }) > 0) continue;
    const release = `releases/${version}.md`;
    add(release, section);
    if (newer) links.add(`${newer} ${release} --relation supersedes`);
    newer = release;
  }
  const collections = ["overview", "quickstart", "guides", "running", "reference", "cli", "releases"];
  add(".any-rag/config.yaml", readFileSync(path.join(demo, ".any-rag", "config.yaml"), "utf8")
    .replace("data.db", "large.db")
    .replace(/collections:\n[\s\S]*(?=access:)/, `collections:\n${collections.map((c) => `  - {name: ${c}, embedder: minilm}\n`).join("")}`));
  run([...collections.map((c) => `any-rag ingest ${c} --collection ${c}`), ...[...links].map((l) => `any-rag link ${l}`)].join(" >/dev/null\n"), large);
}

async function ui(cwd) {
  const port = await new Promise((res, rej) => {
    const s = net.createServer();
    s.once("error", rej);
    s.listen(0, "127.0.0.1", () => { const { port } = s.address(); s.close(() => res(port)); });
  });
  const base = `http://127.0.0.1:${port}`;
  const p = spawn(path.join(dir, "bin", "any-rag"), ["ui", "--listen", `127.0.0.1:${port}`], { env, cwd, stdio: ["ignore", "inherit", "inherit"] });
  servers.push(p);
  for (let i = 0; ; i++) {
    if (p.exitCode !== null || i === 300) throw new Error("ui not ready");
    try { if ((await fetch(base + "/collections")).ok) return base; } catch { /* not yet */ }
    await new Promise((r) => setTimeout(r, 100));
  }
}

async function shot(page, name, max) {
  checkWords(name, await page.evaluate(() =>
    [document.title, document.body.textContent, ...[...document.querySelectorAll("input, textarea, select")].map((e) => e.value)].join("\n")));
  const png = await page.screenshot({ animations: "disabled", caret: "hide" });
  checkChunks(name, png);
  keep(`${name}.png`, png, max);
}

async function largeShot() {
  seedLarge();
  const page = await browser.newPage({ viewport: { width: 1440, height: 900 }, locale: "en-US", reducedMotion: "reduce" });
  // The layout starts from random places: seeded, so it is the same each run.
  await page.addInitScript(() => { let n = 23; Math.random = () => (n = (n * 48271) % 2147483647) / 2147483647; });
  await page.goto(`${await ui(large)}/graph?limit=200`, { waitUntil: "networkidle" });
  await page.locator("#gstat:not(:empty)").waitFor();
  await page.click("#gfull");
  await page.waitForTimeout(1000); // the fit animates
  await shot(page, "graph-large", 600_000); // a hundred nodes do not fit 300 kB
  console.log(`screenshots: graph-large shows ${await page.textContent("#gstat")}`);
}

let browser;
try {
  run("any-rag models pull");
  run("any-rag ingest handbook --collection handbook");
  for (const [name, command] of terminals) terminal(name, command);
  // After them, as the sync edits a document.
  await oidcShot();

  const base = await ui(demo);

  browser = await chromium.launch({ env });
  const context = await browser.newContext({ viewport: { width: 1280, height: 800 }, deviceScaleFactor: 1, locale: "en-US", timezoneId: "UTC", reducedMotion: "reduce" });
  const page = await context.newPage();
  for (const [name, route, ready] of shots) {
    const res = await page.goto(base + route, { waitUntil: "networkidle" });
    if (!res.ok()) throw new Error(`${name}: ${route} answered ${res.status()}`);
    await page.locator(ready).first().waitFor();
    await shot(page, name);
  }
  await syncShot();
  await largeShot();
  // Write only when every picture passed.
  const taken = files.map(([name]) => name).sort().join(" ");
  if (taken !== [...names].sort().join(" ")) throw new Error(`pictures.txt does not list what was taken: ${taken}`);
  rmSync(outs[1], { recursive: true, force: true });
  for (const out of outs) {
    mkdirSync(out, { recursive: true });
    for (const [name, data] of files) writeFileSync(path.join(out, name), data);
    console.log(`screenshots: ${files.length} files written to ${path.relative(root, out)}`);
  }
} finally {
  if (browser) await browser.close();
  for (const p of servers) p.kill();
  rmSync(dir, { recursive: true, force: true });
}
