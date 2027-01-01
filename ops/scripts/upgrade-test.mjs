// Installs one release over another, as a user's upgrade does, with a throwaway hub:
//   node upgrade-test.mjs <old server .tar.gz> <new server .tar.gz>
// The old server starts on an empty folder, is set up and gets a member's record. The new
// one starts on the same folder. Setup, records and database layout must stay, and the
// page must lead to the join page. No node, no relay account, no real coins.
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

const unpack = (tgz, name) => {
  const to = path.join(dir, name);
  fs.mkdirSync(to);
  execFileSync("tar", ["xzf", path.resolve(tgz), "-C", to]);
  return path.join(to, "lokihub");
};
const start = async bin => {
  const p = spawn(bin, [], { cwd: data, env: { PATH: process.env.PATH, HOME: data, WORK_DIR: data, PORT, DATABASE_URI: file, FAKE: process.env.FAKE ?? "" } });
  let log = "", code = null;
  for (const s of [p.stdout, p.stderr]) s.on("data", d => (log = (log + d).slice(-20000)));
  p.on("exit", (c, sig) => (code = c ?? sig));
  for (let i = 0; i < 120; i++) {
    if (code !== null) die(`${path.basename(path.dirname(bin))} server ended at start: ${code}`, log);
    const info = await fetch(`${url}/api/info`).then(r => (r.ok ? r.json() : null), () => null);
    if (info) return { info, stop: async () => {
      p.kill("SIGTERM");
      for (let j = 0; j < 120 && code === null; j++) await sleep(250);
      if (code === null) { p.kill("SIGKILL"); die("the server did not stop in 30 s", log); }
    } };
    await sleep(500);
  }
  die("no answer in 60 s", log);
};
const look = () => {
  const d = new DatabaseSync(file);
  const layout = d.prepare("select name, sql from sqlite_master order by name").all().map(x => `${x.name}|${x.sql}`).join("\n");
  const tables = d.prepare("select name from sqlite_master where type = 'table' and name not like 'sqlite_%' order by name").all();
  const rows = Object.fromEntries(tables.map(t => [t.name, d.prepare(`select count(*) c from "${t.name}"`).get().c]));
  const member = d.prepare("select * from apps where name = 'upgrade-test member'").get();
  d.close();
  return { layout, rows, member: JSON.stringify(member) };
};
const addRecords = () => {
  const d = new DatabaseSync(file), row = { name: "upgrade-test member" };
  for (const c of d.prepare("pragma table_info(apps)").all()) {
    if (c.pk || c.name in row) continue;
    if (/pubkey/.test(c.name)) row[c.name] = "ab".repeat(32);
    else if (/date|time/i.test(c.type)) row[c.name] = "2027-01-01 00:00:00+00:00";
    else if (c.notnull && c.dflt_value === null) row[c.name] = /int|num|bool/i.test(c.type) ? 0 : "";
  }
  // A hub counts as set up once it has reached its node. This one has none, so say it did.
  d.prepare("insert into user_configs (key, value, encrypted, created_at, updated_at) values ('NodeLastStartTime', '1767225600', 0, ?, ?)")
    .run("2027-01-01 00:00:00+00:00", "2027-01-01 00:00:00+00:00");
  const k = Object.keys(row);
  d.prepare(`insert into apps (${k.map(x => `"${x}"`)}) values (${k.map(() => "?")})`).run(...Object.values(row));
  d.close();
};
// 401 is the hub's answer to a wrong password, before it looks at anything else.
const unlocks = async unlockPassword => (await fetch(`${url}/api/unlock`, { method: "POST", headers: { "content-type": "application/json" },
  body: JSON.stringify({ unlockPassword, permission: "full", tokenExpiryDays: 1 }) })).status !== 401;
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
let hub = await start(before);
const from = hub.info.version;
const set = await fetch(`${url}/api/setup`, { method: "POST", headers: { "content-type": "application/json" },
  body: JSON.stringify({ unlockPassword: "upgrade-test", backendType: "FLND", flndAddress: "127.0.0.1:1", flndCertHex: "00", flndMacaroonHex: "00" }) });
if (!set.ok) die(`setup of ${from}: ${set.status} ${await set.text()}`);
await hub.stop();
addRecords();
const a = look();

hub = await start(after);
const to = hub.info.version, page = await links(), kept = hub.info.setupCompleted;
const right = await unlocks("upgrade-test"), wrong = await unlocks("not-the-password");
await hub.stop();
const b = look();
if (from === to) die(`both servers say ${from}`);
if (!kept) die(`${to} asks for a new setup`);
if (!right || wrong) die(`${to}: the old password ${right ? "opens" : "doesn't open"} it, a wrong one ${wrong ? "opens" : "doesn't open"} it`);
if (a.member !== b.member) die(`${to} changed the member's record`);
for (const t of Object.keys(a.rows)) if (!(b.rows[t] >= a.rows[t])) die(`${to} lost rows of ${t}: ${a.rows[t]}, then ${b.rows[t]}`);
if (!page.scripts || !page.join || page.discord) die(`the page of ${to}: ${page.scripts} scripts, ${page.join} join links, ${page.discord} Discord links`);
say(`${from} to ${to}: starts on the old folder, setup, password and member kept, database layout ${a.layout === b.layout ? "unchanged" : "migrated"}; its page has the join link and no Discord link`);
fs.rmSync(dir, { recursive: true });
