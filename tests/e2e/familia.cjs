const { chromium } = require('playwright-core')
const { randomUUID } = require('node:crypto')
const assert = require('node:assert/strict')

const base = process.env.BASE_URL || 'http://localhost:8080'
const password = randomUUID()

async function checkField(page, form, name, message) {
  const field = form.locator('[name="' + name + '"]')
  await form.getByRole('alert').filter({ hasText: message }).waitFor()
  await page.waitForFunction(() => document.activeElement.matches('[aria-invalid=true]'))
  assert.equal(await page.locator('[aria-invalid=true]').count(), 1)
  assert.equal(await page.locator('#field-error').count(), 1)
  assert.ok(await field.evaluate(input => {
    const alert = document.getElementById(input.getAttribute('aria-describedby'))
    const style = getComputedStyle(input)
    return input === document.activeElement && alert === input.closest('label').nextElementSibling &&
      style.borderColor === getComputedStyle(alert).color && style.outlineStyle !== 'none' &&
      input.getBoundingClientRect().top >= 0 && alert.getBoundingClientRect().bottom <= innerHeight &&
      document.documentElement.scrollWidth <= innerWidth
  }))
}

async function checkSignup(page, form, name, email) {
  const message = 'Use uma senha de pelo menos 12 caracteres.'
  const submit = async () => {
    await page.keyboard.press('Tab')
    assert.ok(await form.locator('button').evaluate(button => button === document.activeElement))
    const [response] = await Promise.all([
      page.waitForResponse(base + '/cadastro'), page.keyboard.press('Enter')
    ])
    const id = response.headers()['x-request-id']
    assert.ok(id)
    console.log(response.status(), id)
    return { status: response.status(), id }
  }
  const field = form.locator('[name=senha]')
  await field.fill('á'.repeat(11))
  const invalid = await submit()
  assert.equal(invalid.status, 400)
  await checkField(page, form, 'senha', message)
  assert.ok(await form.locator('button').evaluate(button => button.getBoundingClientRect().bottom <= innerHeight))
  assert.equal(await field.inputValue(), '')
  assert.equal(await form.locator('[name=nome]').inputValue(), name)
  assert.equal(await form.locator('[name=email]').inputValue(), email)

  const session = await page.context().newCDPSession(page)
  const { nodes } = await session.send('Accessibility.getFullAXTree')
  await session.detach()
  const focused = nodes.find(node => node.role.value === 'textbox' &&
    node.properties.some(p => p.name === 'focused' && p.value.value))
  assert.equal(focused.name.value, 'Senha (12 a 256 caracteres)')
  assert.ok(focused.description.value.includes(message))
  assert.ok(focused.properties.some(p => p.name === 'invalid' && p.value.value === 'true'))
  if (process.env.SCREENSHOT_DIR) {
    await page.screenshot({ path: process.env.SCREENSHOT_DIR + '/' + name + '.png' })
  }
  await page.keyboard.type(password)
  assert.equal(await page.locator('[aria-invalid], #field-error').count(), 0)
  const valid = await submit()
  assert.equal(valid.status, 200)
  assert.notEqual(valid.id, invalid.id)
  await page.getByRole('status').filter({ hasText: 'Conta criada.' }).waitFor()
  assert.equal(await page.getByRole('alert').count(), 0)
  assert.equal(await page.locator('form[action="/entrar"] [name=email]').inputValue(), email)
}

async function account(browser, name, link = base) {
  const page = await browser.newPage({
    viewport: { width: 375, height: 760 }, colorScheme: name === 'João' ? 'dark' : 'light'
  })
  page.setDefaultTimeout(8000)
  await page.goto(link)
  const email = randomUUID() + '@example.org'
  if (link !== base) await page.locator('.info').waitFor()
  if (name === 'Ana') {
    const signup = page.locator('form[action="/cadastro"]')
    await signup.locator('button').click()
    await checkField(page, signup, 'nome', 'Preencha este campo.')
  }
  await page.locator('[name=nome]').fill(name)
  for (const path of ['/cadastro', '/entrar']) {
    const form = page.locator('form[action="' + path + '"]')
    await form.locator('[name=email]').fill(email)
    if (path === '/cadastro' && name !== 'Bia') {
      await checkSignup(page, form, name, email)
      continue
    }
    if (path === '/entrar' && name === 'Ana') {
      await form.locator('[name=senha]').fill('incorreta')
      await form.locator('button').click()
      await form.getByRole('alert').waitFor()
      assert.ok(await form.getByRole('alert').evaluate(alert =>
        alert.nextElementSibling.tagName === 'BUTTON' && alert === document.activeElement))
      assert.equal(await form.locator('[name=email]').inputValue(), email)
      assert.equal(await form.locator('[name=senha]').inputValue(), '')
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
    await ana.getByLabel('Fuso horário').fill('Inexistente')
    await ana.getByText('Criar família').click()
    await checkField(ana, ana.locator('form[action="/familias"]'), 'fuso', 'Use um fuso horário válido')
    assert.equal(await ana.getByLabel('Nome da família').inputValue(), 'Casa Verde')
    await ana.getByLabel('Fuso horário').fill('America/Sao_Paulo')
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
    await ana.getByText(/Ainda não há cães/).waitFor()
    const png = await ana.evaluate(() => document.createElement('canvas').toDataURL().split(',')[1])
    for (const name of ['Mel', 'Lua', 'Bento']) {
      await ana.getByText('Cadastrar cão').click()
      await ana.getByLabel('Nome do cão').fill(name)
      await ana.getByLabel('Nascimento').fill('2020-01-01')
      if (name === 'Mel') {
        const profile = ana.locator('form[action="/caes"]')
        const key = await profile.locator('[name=chave]').inputValue()
        await ana.getByLabel('Sexo').selectOption('Fêmea')
        await ana.getByLabel('Notas').fill('Teste <texto> & "aspas"')
        await ana.locator('[name=foto]').setInputFiles({
          name: 'erro.png', mimeType: 'image/png', buffer: Buffer.from('inválida')
        })
        await ana.getByText('Salvar cão').click()
        await checkField(ana, profile, 'foto', 'Escolha uma foto JPEG ou PNG')
        assert.equal(await profile.locator('[name=chave]').inputValue(), key)
        assert.equal(await ana.getByLabel('Nome do cão').inputValue(), name)
        assert.equal(await ana.getByLabel('Nascimento').inputValue(), '2020-01-01')
        assert.equal(await ana.getByLabel('Sexo').inputValue(), 'Fêmea')
        assert.equal(await ana.getByLabel('Notas').inputValue(), 'Teste <texto> & "aspas"')
      }
      await ana.locator('[name=foto]').setInputFiles({
        name: 'teste.png', mimeType: 'image/png', buffer: Buffer.from(png, 'base64')
      })
      await ana.getByText('Salvar cão').click()
      const card = ana.locator('article').filter({ hasText: name })
      await card.getByText('Registrar peso').click()
      if (name === 'Bento') {
        const key = await card.locator('[name=chave]').inputValue()
        const today = await card.getByLabel('Data da pesagem').inputValue()
        await card.getByLabel('Peso (kg)').fill('0')
        await card.getByText('Salvar peso').click()
        await checkField(ana, card, 'peso', 'Informe de 0,001')
        await card.getByLabel('Peso (kg)').fill('9,125')
        await card.getByLabel('Data da pesagem').fill('2019-12-31')
        await card.getByText('Salvar peso').click()
        await checkField(ana, card, 'data', 'a partir do nascimento')
        assert.equal(await ana.locator('details[open]').count(), 1)
        assert.equal(await card.locator('[name=chave]').inputValue(), key)
        assert.equal(await card.getByLabel('Peso (kg)').inputValue(), '9,125')
        await card.getByLabel('Data da pesagem').fill(today)
      }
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
