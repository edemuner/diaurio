const cacheName = 'diaurio-static-10'
const assets = ['/', '/app.js', '/manifest.webmanifest', '/icone-192.png', '/icone-512.png']

self.addEventListener('install', event => {
  event.waitUntil(caches.open(cacheName).then(cache => cache.addAll(assets)))
})
self.addEventListener('activate', event => {
  event.waitUntil((async () => {
    for (const name of await caches.keys()) {
      if (name.startsWith('diaurio-static-') && name !== cacheName) await caches.delete(name)
    }
    await clients.claim()
  })())
})

self.addEventListener('fetch', event => {
  const request = event.request
  const url = new URL(request.url)
  if (request.method !== 'GET' || url.origin !== location.origin || url.search || !assets.includes(url.pathname)) return
  event.respondWith(fetch(request).catch(async () => (await caches.open(cacheName)).match(request)))
})

self.addEventListener('push', event => {
  const [kind, id] = (event.data?.text() || '').split(' ')
  const body = kind === 'conclusao'
    ? 'Um cuidado foi registrado. Confira Hoje.'
    : 'Há um lembrete na agenda. Confira Hoje.'
  event.waitUntil(self.registration.showNotification('DiÁUrio', {body, icon: '/icone-192.png', tag: id}))
})
self.addEventListener('notificationclick', event => {
  event.notification.close()
  event.waitUntil((async () => {
    const [page] = await clients.matchAll({type: 'window'})
    if (!page) return clients.openWindow('/')
    await page.focus()
    page.postMessage('atualizar')
  })())
})
