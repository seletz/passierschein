// Service worker of the spike. It has no fetch handler and no cache: the
// code of the page always comes from the daemon.
"use strict";
self.addEventListener("install", () => self.skipWaiting());
self.addEventListener("activate", (e) => e.waitUntil(self.clients.claim()));
// Fixed text. The worker ignores the payload, so a wrong payload cannot put
// a name on the lock screen.
self.addEventListener("push", (e) => {
  e.waitUntil(self.registration.showNotification("Passierschein", {
    body: "Eine Anfrage wartet.", tag: "a38-request", icon: "/icon.svg",
  }));
});
self.addEventListener("notificationclick", (e) => {
  e.notification.close();
  e.waitUntil(self.clients.openWindow("/"));
});
