// Installs one release over another, as a user's upgrade does, with a throwaway hub:
//   node upgrade-test.mjs <old server .tar.gz> <new server .tar.gz> <flnd .tar.gz> <lokid .tar.gz>
// The old server is set up on an empty folder, starts on a real node (flnd, on a private
// test chain) and gets a member. It is then started once more, as a control: what fails
// there is this test's fault, not the new version's. Then the new server starts on the
// same folder. Setup, password, node, member, records and database layout must stay, and
// the page must lead to the join page. No real network, relay or coins.
import { spawn, execFileSync } from "node:child_process";
import { DatabaseSync } from "node:sqlite";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";

const dir = fs.mkdtempSync(path.join(os.tmpdir(), "hub-")), data = path.join(dir, "data"), file = path.join(data, "nwc.db");
const PORT = process.env.PORT ?? "16100", url = `http://127.0.0.1:${PORT}`;
fs.mkdirSync(data);
const say = t => console.log(`::notice title=Upgrade test::${t}`);
const die = (t, log = "") => {
  console.log(`::error title=Upgrade test::${t}${log && " | " + log.trim().split("\n").slice(-8).join(" | ").slice(0, 1500)}`);
  process.exit(1);
};
const sleep = ms => new Promise(r => setTimeout(r, ms));

const kids = [];
process.on("exit", () => kids.forEach(k => k.kill("SIGKILL")));
const unpack = (tgz, name, bin = "lokihub") => {
  const to = path.join(dir, name);
  fs.mkdirSync(to);
  execFileSync("tar", ["--no-same-owner", "-xzf", path.resolve(tgz), "-C", to]);
  return path.join(to, bin);
};
const start = async bin => {
  const p = spawn(bin, [], { cwd: data, env: { PATH: process.env.PATH, HOME: data, WORK_DIR: data, PORT, NETWORK: "regtest", NWC_RELAY: "ws://127.0.0.1:9", DATABASE_URI: file, FAKE: process.env.FAKE ?? "" } });
  kids.push(p);
  let log = "", code = null;
  for (const s of [p.stdout, p.stderr]) s.on("data", d => (log = (log + d).slice(-20000)));
  p.on("exit", (c, sig) => (code = c ?? sig));
  for (let i = 0; i < 120; i++) {
    if (code !== null) die(`${path.basename(path.dirname(bin))} server ended at start: ${code}`, log);
    const info = await fetch(`${url}/api/info`).then(r => (r.ok ? r.json() : null), () => null);
    if (info) return { info, log: () => log, stop: async () => {
      p.kill("SIGTERM");
      for (let j = 0; j < 240 && code === null; j++) await sleep(250);
      if (code === null) { p.kill("SIGKILL"); die("the server did not stop in 60 s", log); }
    } };
    await sleep(500);
  }
  die("no answer in 60 s", log);
};
const MEMBER = "upgrade-test member", PASSWORD = "upgrade-test";
const look = () => {
  const d = new DatabaseSync(file);
  const layout = d.prepare("select name, sql from sqlite_master order by name").all().map(x => `${x.name}|${x.sql}`).join("\n");
  const tables = d.prepare("select name from sqlite_master where type = 'table' and name not like 'sqlite_%' order by name").all();
  const rows = Object.fromEntries(tables.map(t => [t.name, d.prepare(`select count(*) c from "${t.name}"`).get().c]));
  const member = d.prepare(`select * from apps where name = '${MEMBER}'`).get();
  d.close();
  return { layout, rows, member };
};
const post = (at, body, token) => fetch(`${url}${at}`, { method: "POST", body: JSON.stringify(body),
  headers: { "content-type": "application/json", ...(token && { authorization: `Bearer ${token}` }) } });
// The hub takes one unlock a second and answers 429 to the next, which says nothing about the password.
const unlock = async unlockPassword => {
  for (let i = 0; i < 5; i++) {
    await sleep(1500);
    const { status } = await post("/api/unlock", { unlockPassword, permission: "full", tokenExpiryDays: 1 });
    if (status !== 429) return status;
  }
  return 429;
};
// Starts the hub on its node, as the owner does with the password. The node may need a moment.
const run = async (hub, label) => {
  let last = "";
  for (let i = 0; i < 10; i++) {
    const r = await post("/api/start", { unlockPassword: PASSWORD });
    const t = await r.text();
    if (r.status === 200) {
      const { token } = JSON.parse(t), info = await fetch(`${url}/api/info`, { headers: { authorization: `Bearer ${token}` } }).then(x => x.json());
      const node = await fetch(`${url}/api/node/connection-info`, { headers: { authorization: `Bearer ${token}` } }).then(x => x.json());
      return { token, version: info.version, setup: info.setupCompleted, running: info.running, node: node.pubkey };
    }
    last = `${r.status} ${t.slice(0, 200)}`;
    await sleep(3000);
  }
  die(`${label} does not start on its node: ${last}`, hub.log());
};
// A server started on a folder that is set up: what a user meets there. It tells its version only after the password.
const check = async (bin, node, label) => {
  const hub = await start(bin);
  if (!hub.info.setupCompleted) die(`${label} asks for a new setup`, hub.log());
  // After a restart the hub gives out no session before the password has started it.
  const { status: wrong } = await post("/api/start", { unlockPassword: "not-the-password" });
  if (wrong !== 401) die(`${label}: start answers ${wrong} to a wrong password (401 expected)`, hub.log());
  // /api/start allows one attempt a second. Let its bucket refill before the right password.
  await sleep(1500);
  const page = await links(), on = await run(hub, label);
  const right = await unlock(PASSWORD);
  if (right !== 200) die(`${label}: unlock answers ${right} after starting (200 expected)`);
  if (!on.running || on.node !== node) die(`${label}: running ${on.running}, on node ${on.node} instead of ${node}`, hub.log());
  await hub.stop();
  return { v: on.version, page, ...look() };
};
// A real node on a private chain that has nothing but its first block.
const startNode = async (flnd, lokid) => {
  const lnd = path.join(dir, "flnd"), out = {}, sh = (name, bin, args) => {
    const p = spawn(bin, args, { cwd: dir, env: { PATH: process.env.PATH, HOME: dir } });
    kids.push(p);
    out[name] = "";
    for (const s of [p.stdout, p.stderr]) s.on("data", d => (out[name] = (out[name] + d).slice(-8000)));
    p.on("exit", c => (out.ended ??= `${name} ended: ${c}`));
  };
  const all = () => `${out.ended ?? ""}\n${out.lokid}\n${out.flnd ?? ""}`;
  sh("lokid", lokid, ["--regtest", `--datadir=${dir}/lokid`, `--logdir=${dir}/lokid-log`, "--listen=127.0.0.1:25212", "--rpclisten=127.0.0.1:25999",
    "--rpcuser=t", "--rpcpass=t", "--notls", "--nodnsseed", "--nobanning", "--miningaddr=fcrt1qqurswpc8qurswpc8qurswpc8qurswpc8twzy0z"]);
  const mine = () => fetch("http://127.0.0.1:25999/", { method: "POST", headers: { authorization: `Basic ${btoa("t:t")}` },
    body: '{"jsonrpc":"1.0","id":1,"method":"generate","params":[1]}' }).then(r => r.json()).then(r => !r.error, () => false);
  for (let i = 0; !(await mine()); i++) { if (i > 60 || out.ended) die("the test chain does not start", all()); await sleep(1000); }
  sh("flnd", flnd, [`--lnddir=${lnd}`, "--flokicoin.active", "--flokicoin.regtest", "--flokicoin.node=neutrino", "--neutrino.connect=127.0.0.1:25212",
    "--noseedbackup", "--nobootstrap", "--norest", "--listen=127.0.0.1:27001", "--rpclisten=127.0.0.1:27011"]);
  const find = name => (fs.existsSync(lnd) ? fs.readdirSync(lnd, { recursive: true }) : []).find(f => path.basename(f) === name);
  for (let i = 0; !(find("admin.macaroon") && find("tls.cert")); i++) { if (i > 90 || out.ended) die("the test node does not start", all()); await sleep(1000); }
  const hex = name => fs.readFileSync(path.join(lnd, find(name))).toString("hex");
  return { flndAddress: "127.0.0.1:27011", flndCertHex: hex("tls.cert"), flndMacaroonHex: hex("admin.macaroon") };
};
// Every script the page loads, and the ones those name.
const links = async () => {
  const seen = new Set(), todo = [...(await (await fetch(`${url}/`)).text()).matchAll(/(?:src|href)="([^"]+\.js)"/g)].map(m => m[1]);
  let join = 0, discord = 0;
  while (todo.length) {
    const u = new URL(todo.pop(), `${url}/`).href;
    if (seen.has(u)) continue;
    seen.add(u);
    const r = await fetch(u);
    if (!r.ok) continue;
    const t = await r.text();
    join += t.split("docs.flokicoin.org/join").length - 1;
    discord += t.split("flokicoin.org/discord").length - 1;
    for (const m of t.matchAll(/["'](?:\.\/|\/?assets\/)([\w.-]+\.js)["']/g)) todo.push(`/assets/${m[1]}`);
  }
  return { scripts: seen.size, join, discord };
};

const [before, after] = [unpack(process.argv[2], "old"), unpack(process.argv[3], "new")];
const node = await startNode(unpack(process.argv[4], "flnd-bin", "flnd"), unpack(process.argv[5], "lokid-bin", "lokid"));

const hub = await start(before), from = hub.info.version;
if (hub.info.setupCompleted) die(`${from} counts an empty folder as set up`);
const set = await post("/api/setup", { unlockPassword: PASSWORD, backendType: "FLND", ...node });
if (!set.ok) die(`setup of ${from}: ${set.status} ${await set.text()}`);
const first = await run(hub, from);
if (!first.setup || !first.running || !first.node) die(`${from} on its node: setup done ${first.setup}, running ${first.running}, node ${first.node}`, hub.log());
const made = await post("/api/apps", { name: MEMBER, scopes: ["get_info", "make_invoice", "pay_invoice"], maxAmount: 1000, budgetRenewal: "monthly" }, first.token);
if (!made.ok) die(`${from} can't add a member: ${made.status} ${await made.text()}`);
await hub.stop();
const a = look();
const again = await check(before, first.node, `${from}, started again,`);
const b = await check(after, first.node, "the new version"), to = b.v, page = b.page;

if (from === to) die(`both servers say ${from}`);
if (!a.member || !again.member) die(`${from} itself lost the member`);
if (!b.member) die(`${to} lost the member`);
// What the old version changes by itself at a restart says nothing about the new one.
const changed = Object.keys(a.member).filter(k => a.member[k] === again.member[k] && a.member[k] !== b.member[k]);
if (changed.length) die(`${to} changed the member's ${changed.join(", ")}`);
for (const t of Object.keys(again.rows)) if (!(b.rows[t] >= again.rows[t])) die(`${to} lost rows of ${t}: ${again.rows[t]}, then ${b.rows[t]}`);
if (!page.scripts || !page.join || page.discord) die(`the page of ${to}: ${page.scripts} scripts, ${page.join} join links, ${page.discord} Discord links`);
say(`${from} on a real node: set up, restarts, password and member kept`);
say(`${from} to ${to}: starts on the old folder and the same node, no new setup; password, member and records kept, database layout ${again.layout === b.layout ? "unchanged" : "migrated"}; its page has the join link and no Discord link`);
kids.forEach(k => k.kill("SIGKILL"));
fs.rmSync(dir, { recursive: true, force: true });
process.exit(0);
