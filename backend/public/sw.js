// Service worker de los avisos del navegador (Web Push). Muestra el aviso
// aunque la página esté cerrada y, al tocarlo, abre (o enfoca) la página de
// su enlace: la conversación, la cita o la campana.
'use strict';

self.addEventListener('install', () => self.skipWaiting());
self.addEventListener('activate', (event) => event.waitUntil(self.clients.claim()));

self.addEventListener('push', (event) => {
    let data = {};
    try {
        data = event.data ? event.data.json() : {};
    } catch {
        data = { title: event.data ? event.data.text() : '' };
    }
    const link = data.link || '/notifications';
    event.waitUntil(
        (async () => {
            // Si la página de ese enlace ya está a la vista, no hace falta avisar.
            const windows = await self.clients.matchAll({ type: 'window', includeUncontrolled: true });
            const visible = windows.some(
                (c) => c.visibilityState === 'visible' && new URL(c.url).pathname === link,
            );
            if (visible) return;
            await self.registration.showNotification(data.title || 'MR Nails', {
                body: data.body || '',
                tag: data.tag || undefined,
                icon: '/favicon.ico',
                badge: '/favicon.ico',
                data: { link },
            });
        })(),
    );
});

self.addEventListener('notificationclick', (event) => {
    event.notification.close();
    const link = (event.notification.data && event.notification.data.link) || '/notifications';
    const target = new URL(link, self.location.origin).href;
    event.waitUntil(
        (async () => {
            const windows = await self.clients.matchAll({ type: 'window', includeUncontrolled: true });
            for (const client of windows) {
                if (new URL(client.url).origin !== self.location.origin) continue;
                await client.focus();
                if (client.url !== target && 'navigate' in client) await client.navigate(target);
                return;
            }
            await self.clients.openWindow(target);
        })(),
    );
});
