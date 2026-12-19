const { chromium } = require('playwright-core')
const { randomUUID } = require('node:crypto')
const assert = require('node:assert/strict')

const base = process.env.BASE_URL || 'http://localhost:8080'
const email = randomUUID() + '@example.org'
const password = randomUUID()
const duplicate = 'Este e-mail já está cadastrado. Entre com ele ou use outro e-mail para criar uma conta.'

async function checkError(page, form, field, message) {
  const alert = form.getByRole('alert')
  await alert.filter({ hasText: message }).waitFor()
  assert.equal(await page.getByRole('alert').count(), 1)
  const current = field ? form.locator('[name="' + field + '"]') : alert
  assert.ok(await current.evaluate(node => node === document.activeElement))
  assert.equal(await page.locator('[aria-invalid]').count(), field ? 1 : 0)
  assert.equal(await page.locator('[aria-describedby="field-error"]').count(), field ? 1 : 0)
  if (field) {
    assert.equal(await current.getAttribute('aria-invalid'), 'true')
    assert.equal(await current.getAttribute('aria-describedby'), await alert.getAttribute('id'))
  }
}

async function test() {
  const browser = await chromium.launch({ channel: 'chrome' })
  try {
    const context = await browser.newContext({ viewport: { width: 375, height: 760 }, locale: 'pt-BR' })
    const created = await context.request.post(base + '/cadastro', {
      headers: { Origin: base }, data: { nome: 'Ana', email, senha: password }
    })
    assert.equal(created.status(), 200)
    await context.clearCookies()
    const page = await context.newPage()
    page.setDefaultTimeout(8000)
    page.on('pageerror', error => { throw error })
    await page.goto(base)
    const login = page.locator('form[action="/entrar"]')
    const signup = page.locator('form[action="/cadastro"]')
    const submit = async (form, senha, status) => {
      await form.locator('[name=senha]').fill(senha)
      const url = base + await form.getAttribute('action')
      // Antes da resposta, a tentativa anterior já deve ter saído da tela.
      await page.route(url, async route => {
        assert.equal(await page.locator('[role=alert], [aria-invalid], [aria-describedby="field-error"]').count(), 0)
        await route.continue()
      }, { times: 1 })
      const [response] = await Promise.all([page.waitForResponse(url), form.locator('button').click()])
      assert.equal(response.status(), status)
      if (!response.ok()) assert.equal(await form.locator('[name=senha]').inputValue(), '')
      return response.json()
    }

    await login.locator('[name=email]').fill(email)
    await signup.locator('[name=nome]').fill('Bia')
    await signup.locator('[name=email]').fill(email)
    const refused = await submit(login, 'incorreta', 401)
    assert.equal(refused.message, 'Confira seu e-mail e senha e tente novamente.')
    await checkError(page, login, null, refused.message)
    const conflict = await submit(signup, password, 409)
    assert.deepEqual(conflict, { code: 'email_cadastrado', field: 'email', message: duplicate })
    await checkError(page, signup, 'email', duplicate)
    assert.equal((await (await context.request.get(base + '/hoje')).json()).autenticado, false)
    await submit(login, 'incorreta', 401)
    await checkError(page, login, null, refused.message)

    // A validação nativa interrompe o envio antes do evento submit.
    await signup.locator('button').click()
    await checkError(page, signup, 'senha', 'Preencha este campo.')
    await login.locator('button').click()
    await checkError(page, login, 'senha', 'Preencha este campo.')
    assert.equal(await signup.locator('[name=nome]').inputValue(), 'Bia')
    for (const form of [login, signup]) assert.equal(await form.locator('[name=email]').inputValue(), email)

    await submit(login, password, 200)
    const logout = page.getByText('Sair', { exact: true })
    await logout.waitFor()
    assert.equal(await page.locator('[role=alert], [aria-invalid], #field-error').count(), 0)
    await logout.click()
    const unavailable = 'Não foi possível confirmar o cadastro. Tente entrar antes de criar a conta de novo.'
    await page.route(base + '/cadastro', route => route.fulfill({
      status: 503, json: { code: 'servico_indisponivel', message: unavailable }
    }), { times: 1 })
    await signup.locator('[name=nome]').fill('Bia')
    await signup.locator('[name=email]').fill(email)
    await signup.locator('[name=senha]').fill(password)
    await signup.locator('button').click()
    await checkError(page, signup, null, unavailable)
    await login.locator('button').click()
    await checkError(page, login, 'email', 'Preencha este campo.')
    await context.setOffline(true)
    await page.locator('#connection .offline').waitFor()
    assert.ok(await signup.locator('button').isDisabled())
    await signup.evaluate(form => form.reportValidity())
    await checkError(page, signup, 'senha', 'Preencha este campo.')
    assert.ok(await page.locator('#connection .offline').isVisible())
    console.log('Tentativas alternadas, e-mail repetido, validação nativa, foco, conexão e entrada verificados.')
  } finally {
    await browser.close()
  }
}

test().catch(error => {
  console.error(error)
  process.exitCode = 1
})
