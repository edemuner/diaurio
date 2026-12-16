const { chromium } = require('playwright-core')
const { randomUUID } = require('node:crypto')
const assert = require('node:assert/strict')

const base = process.env.BASE_URL || 'http://localhost:8080'
const password = randomUUID()

async function account(browser, name, link = base) {
  const page = await browser.newPage({ viewport: { width: 375, height: 760 } })
  await page.goto(link)
  const email = randomUUID() + '@example.org'
  await page.locator('[name=nome]').fill(name)
  for (const path of ['/cadastro', '/entrar']) {
    const form = page.locator('form[action="' + path + '"]')
    await form.locator('[name=email]').fill(email)
    if (path === '/cadastro' && name === 'Ana') {
      const submit = async senha => {
        await form.locator('[name=senha]').fill(senha)
        const [response] = await Promise.all([
          page.waitForResponse(base + path),
          form.locator('button').click()
        ])
        const id = response.headers()['x-request-id']
        assert.ok(id)
        console.log(response.status(), id)
        return { status: response.status(), id }
      }
      const invalid = await submit('curta123')
      assert.equal(invalid.status, 400)
      await page.getByText('Use uma senha de pelo menos 12 bytes.').waitFor()
      const valid = await submit(password)
      assert.equal(valid.status, 200)
      assert.notEqual(valid.id, invalid.id)
      await page.getByText('Conta criada. Entre com seu e-mail e senha.').waitFor()
      continue
    }
    await form.locator('[name=senha]').fill(password)
    await form.locator('button').click()
  }
  await page.getByText('Sair', { exact: true }).waitFor()
  return page
}

async function test() {
  const browser = await chromium.launch({ channel: 'chrome' })
  try {
    const ana = await account(browser, 'Ana')
    await ana.getByLabel('Nome da família').fill('Casa Verde')
    await ana.getByText('Criar família').click()
    await ana.getByText('Criar convite').click()
    const link = await ana.getByLabel('Link do convite').inputValue()
    const joao = await account(browser, 'João', link)
    await joao.getByText('Entrar em Casa Verde?').waitFor()
    await joao.getByText('Aceitar convite').click()
    await joao.getByText('Ana', { exact: true }).waitFor()
    await ana.goto(base)
    await ana.getByText('João', { exact: true }).waitFor()
    const bia = await account(browser, 'Bia', link)
    await bia.getByText('Grupo ou convite indisponível.').waitFor()
    await bia.goto(base)
    assert.equal(await bia.getByText('Casa Verde').count(), 0)
    console.log('Família verificada em três contextos do Chrome.')
    ana.setDefaultTimeout(5000)
    await ana.getByText(/Ainda não há cães/).waitFor()
    const png = await ana.evaluate(() => document.createElement('canvas').toDataURL().split(',')[1])
    for (const name of ['Mel', 'Lua', 'Bento']) {
      await ana.getByText('Cadastrar cão').click()
      await ana.getByLabel('Nome do cão').fill(name)
      await ana.getByLabel('Nascimento').fill('2020-01-01')
      await ana.locator('[name=foto]').setInputFiles({
        name: 'teste.png', mimeType: 'image/png', buffer: Buffer.from(png, 'base64')
      })
      await ana.getByText('Salvar cão').click()
      const card = ana.locator('article').filter({ hasText: name })
      await card.getByText('Registrar peso').click()
      await card.getByLabel('Peso (kg)').fill('9,125')
      await card.getByText('Salvar peso').click()
      await card.getByText('9,125 kg').waitFor()
    }
    await joao.goto(base)
    const first = joao.locator('article').first()
    const photo = await first.locator('img').getAttribute('src')
    const data = await first.locator('form').evaluate(form => Object.fromEntries(new FormData(form)))
    const send = (page, peso) => page.request.post(base + '/pesagens', {
      form: { ...data, data: '2021-01-01', peso }, headers: { Origin: base }, maxRedirects: 0
    }).then(response => response.status())
    assert.equal((await bia.request.get(base + photo)).status(), 404)
    assert.equal(await send(bia, '5'), 404)
    assert.deepEqual(await Promise.all([send(joao, '5'), send(joao, '5')]), [303, 303])
    assert.equal(await send(joao, '6'), 409)
    for (const colorScheme of ['light', 'dark']) {
      await joao.emulateMedia({ colorScheme })
      await joao.goto(base)
      assert.equal(await joao.locator('article').count(), 3)
      assert.equal(await joao.getByText('9,125 kg').count(), 3)
      assert.equal(await joao.locator('article').filter({ hasText: /anos/ }).count(), 3)
      assert.ok(await joao.evaluate(() => document.documentElement.scrollWidth <= innerWidth &&
        [...document.images].every(img => img.naturalWidth > 0)))
    }
    console.log('Três perfis, fotos privadas, temas, pesagens e reenvio verificados.')
  } finally {
    await browser.close()
  }
}

test().catch(error => {
  console.error(error)
  process.exitCode = 1
})
