const { chromium } = require('playwright-core')
const { randomUUID } = require('node:crypto')
const assert = require('node:assert/strict')

const base = process.env.BASE_URL || 'http://localhost:8080'

async function test() {
  const browser = await chromium.launch({ channel: 'chrome' })
  try {
    const context = await browser.newContext({ viewport: { width: 320, height: 680 }, locale: 'pt-BR' })
    const created = await context.request.post(base + '/cadastro', {
      headers: { Origin: base }, data: { nome: 'Ana', email: randomUUID() + '@example.org', senha: randomUUID() }
    })
    assert.equal(created.status(), 200)
    const page = await context.newPage()
    page.setDefaultTimeout(8000)
    page.on('pageerror', error => { throw error })
    const button = name => page.getByRole('button', { name, exact: true })
    const open = button('Configurações')
    const back = button('Voltar para Hoje')
    const title = page.getByRole('heading', { name: 'Configurações', level: 2 })
    const draft = page.getByLabel('Nome da família')
    const push = page.locator('#pushStatus')
    const install = page.locator('#installStatus')

    // Nenhuma assinatura ou notificação deve chegar a um provedor real.
    const config = { chave: '', ativo: false }
    const writes = []
    await page.route(base + '/avisos**', route => {
      const request = route.request()
      if (request.method() === 'GET') return route.fulfill({ json: config })
      writes.push(new URL(request.url()).pathname)
      config.ativo = request.url() === base + '/avisos'
      return route.fulfill({ json: { ok: true } })
    })
    await page.goto(base)
    await page.waitForFunction(() => navigator.serviceWorker.controller)
    await draft.fill('Casa Verde')
    async function checkNavigation(colorScheme, status, goBack) {
      await page.emulateMedia({ colorScheme })
      assert.ok(await push.isHidden() && await install.isHidden())
      await open.press('Enter')
      await title.waitFor()
      assert.ok(await title.evaluate(node => node === document.activeElement))
      assert.ok(await draft.isHidden())
      for (const name of ['Instalação', 'Notificações']) {
        await page.getByRole('heading', { name, level: 3 }).waitFor()
      }
      await push.filter({ hasText: status }).waitFor()
      assert.ok(await button('Ativar avisos').isHidden())
      assert.match(await install.innerText(), /Tela de Início/i)
      assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth))
      await goBack()
      await open.waitFor()
      assert.ok(await open.evaluate(node => node === document.activeElement))
      assert.equal(await draft.inputValue(), 'Casa Verde')
    }
    await checkNavigation('light', /servidor/i, () => back.press('Enter'))
    await context.grantPermissions([], { origin: base })
    await checkNavigation('dark', /bloquead/i, () => page.goBack())

    await context.grantPermissions(['notifications'], { origin: base })
    await page.evaluate(() => {
      const prompt = new Event('beforeinstallprompt', { cancelable: true })
      prompt.userChoice = Promise.resolve({ outcome: 'accepted' })
      prompt.prompt = async () => {
        window.prompted = true
        return prompt.userChoice
      }
      window.dispatchEvent(prompt)
      let subscription = null
      PushManager.prototype.getSubscription = async () => subscription
      PushManager.prototype.subscribe = async () => {
        subscription = {
          toJSON: () => ({ endpoint: 'https://example.org/push', keys: { p256dh: 'teste', auth: 'teste' } }),
          unsubscribe: async () => {
            subscription = null
            return true
          }
        }
        return subscription
      }
    })
    config.chave = 'AQID'
    await open.click()
    await button('Instalar no aparelho').click()
    assert.ok(await page.evaluate(() => window.prompted))
    await page.evaluate(() => window.dispatchEvent(new Event('appinstalled')))
    await install.filter({ hasText: /instalado/i }).waitFor()
    assert.ok(await button('Instalar no aparelho').isHidden())
    assert.deepEqual(writes, [])
    await button('Ativar avisos').click()
    await button('Desativar avisos').waitFor()
    await back.click()
    await open.click()
    await button('Desativar avisos').click()
    await button('Ativar avisos').waitFor()
    assert.deepEqual(writes, ['/avisos', '/avisos/desativar'])

    await back.click()
    await page.unroute(base + '/avisos**')
    await context.clearCookies()
    await open.click()
    await button('Entrar').waitFor()
    assert.ok(await open.isHidden() && await title.isHidden())
    assert.equal(await draft.count(), 0)
    console.log('Configurações sem família, navegação, foco, rascunho, instalação, avisos e perda de sessão verificados.')
  } finally {
    await browser.close()
  }
}

test().catch(error => {
  console.error(error)
  process.exitCode = 1
})
