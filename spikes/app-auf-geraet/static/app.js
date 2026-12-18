// Single-page app of the spike. It shows the open requests. The decision
// with a passkey is part of spikes/freigabe-auf-geraet and not repeated.
"use strict";
const $ = (id) => document.getElementById(id);
const el = (tag, text) => { const e = document.createElement(tag); e.textContent = text ?? ""; return e; };
const bytes = (s) => Uint8Array.from(atob(s.replace(/-/g, "+").replace(/_/g, "/")), (c) => c.charCodeAt(0));

function card(v) {
  const s = el("section");
  s.append(el("h2", "Geprüft vom Daemon"));
  const dl = el("dl");
  for (const [k, x] of [["Welt", v.facts.world], ["VM", v.facts.vm_name], ["Projekt", v.facts.project], ["Umgebung", v.facts.env]]) {
    dl.append(el("dt", k), el("dd", x));
  }
  s.append(dl);
  for (const r of v.facts.refs) {
    const l = el("label"), c = el("input");
    c.type = "checkbox";
    c.value = r;
    l.append(c, " " + r);
    s.append(l);
  }
  const a = el("div");
  a.className = "claims";
  a.append(el("h2", "Angaben des Agents (nicht geprüft)"), el("p", `${v.claims.session_name}: ${v.claims.reason}`));
  s.append(a);
  return s;
}

async function load() {
  try {
    const r = await fetch("/api/requests");
    if (!r.ok) throw new Error(String(r.status));
    const list = await r.json();
    $("requests").replaceChildren(...list.map(card));
    $("status").textContent = list.length ? `${list.length} Anfrage wartet` : "Keine Anfrage wartet";
  } catch {
    $("requests").replaceChildren();
    $("status").textContent = "Der Mac ist nicht erreichbar.";
  }
}

// iOS shows the permission dialog only from a user gesture.
$("notify").addEventListener("click", async () => {
  const reg = await navigator.serviceWorker.ready;
  if (await Notification.requestPermission() !== "granted") return;
  const { key } = await (await fetch("/api/push/key")).json();
  const sub = await reg.pushManager.subscribe({ userVisibleOnly: true, applicationServerKey: bytes(key) });
  await fetch("/api/push/subscription", { method: "POST", body: JSON.stringify(sub) });
});

navigator.serviceWorker.register("/sw.js");
document.addEventListener("visibilitychange", () => { if (!document.hidden) load(); });
load();
