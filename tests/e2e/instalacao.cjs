const { chromium } = require('playwright-core')
const assert = require('node:assert/strict')
const base = process.env.BASE_URL || 'http://localhost:8080'

// O Chrome bloqueia a instalação nos contextos anônimos do teste da família.
async function test() {
  const context = await chromium.launchPersistentContext('', {channel: 'chrome', permissions: ['notifications']})
  try {
    const page = context.pages()[0]
    const session = await context.newCDPSession(page)
    let registrationId
    session.on('ServiceWorker.workerRegistrationUpdated', ({registrations}) => {
      for (const reg of registrations) {
        if (reg.scopeURL === base + '/') registrationId = reg.registrationId
      }
    })
    await session.send('ServiceWorker.enable')
    // Prepare um cache antigo na mesma origem, antes de registrar o service worker.
    await page.goto(base + '/healthz')
    await page.evaluate(async () => {
      const old = await caches.open('diaurio-static-12')
      await old.put('/app.js', new Response('versão antiga'))
    })
    await page.goto(base)
    await page.waitForFunction(() => navigator.serviceWorker.controller)
    await page.waitForFunction(async () => !await caches.has('diaurio-static-12'))
    for (const path of ['/', '/app.js']) {
      const cached = await page.evaluate(async path => (await caches.match(path)).text(), path)
      assert.equal(cached, await (await context.request.get(base + path)).text())
    }
    assert.deepEqual((await session.send('Page.getInstallabilityErrors')).installabilityErrors, [])
    const app = {manifestId: base + '/'}
    await session.send('PWA.install', app)
    try {
      await session.send('PWA.getOsAppState', app)
      for (const [kind, text] of [
        ['lembrete', 'Há um lembrete na agenda. Confira Hoje.'],
        ['conclusao', 'Um cuidado foi registrado. Confira Hoje.']
      ]) {
        await session.send('ServiceWorker.deliverPushMessage', {origin: base, registrationId, data: kind + ' teste'})
        await page.waitForFunction(async body => {
          const list = await (await navigator.serviceWorker.ready).getNotifications()
          return list.length === 1 && list[0].title === 'DiÁUrio' && list[0].body === body
        }, text)
      }
      console.log('PWA instalada e dois avisos simulados pelo Chrome verificados.')
    } finally {
      await session.send('PWA.uninstall', app)
    }
  } finally {
    await context.close()
  }
}

test().catch(error => {
  console.error(error)
  process.exitCode = 1
})
