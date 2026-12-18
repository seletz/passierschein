// Device page script of the spike. It is not run by any test: no browser,
// no real passkey. It shows the order of the calls only.
"use strict";
const b64u = {
  dec: (s) => Uint8Array.from(atob(s.replace(/-/g, "+").replace(/_/g, "/")), (c) => c.charCodeAt(0)),
  enc: (b) => btoa(String.fromCharCode(...new Uint8Array(b))).replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/, ""),
};
const id = document.body.dataset.request;
const viewHash = document.body.dataset.viewHash;
const approve = document.getElementById("freigeben");
// D31: the confirm button is active only after 1.5 s; no default button.
setTimeout(() => { approve.disabled = false; }, 1500);

async function decide(decision) {
  const scope = decision === "approve"
    ? [...document.querySelectorAll("input[name=ref]:checked")].map((e) => e.value)
    : [];
  const begin = await fetch(`/api/freigabe/${id}/begin`, {
    method: "POST", body: JSON.stringify({ decision, scope, view_hash: viewHash }),
  }).then((r) => r.json());
  const pk = begin.options.publicKey;
  pk.challenge = b64u.dec(pk.challenge);
  (pk.allowCredentials || []).forEach((c) => { c.id = b64u.dec(c.id); });
  const a = await navigator.credentials.get({ publicKey: pk });
  const body = {
    id: a.id, rawId: b64u.enc(a.rawId), type: a.type,
    response: {
      clientDataJSON: b64u.enc(a.response.clientDataJSON),
      authenticatorData: b64u.enc(a.response.authenticatorData),
      signature: b64u.enc(a.response.signature),
      userHandle: a.response.userHandle ? b64u.enc(a.response.userHandle) : null,
    },
  };
  await fetch(`/api/freigabe/${id}/finish`, { method: "POST", body: JSON.stringify(body) });
}
approve.addEventListener("click", () => decide("approve"));
document.getElementById("ablehnen").addEventListener("click", () => decide("deny"));
