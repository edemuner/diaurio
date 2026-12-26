const { chromium } = require('playwright-core')
const { randomUUID } = require('node:crypto')
const assert = require('node:assert/strict')

const base = process.env.BASE_URL || 'http://localhost:8080'
const button = (scope, name) => scope.getByRole('button', { name, exact: true })
const register = scope => button(scope, 'Cadastrar cão')
const groups = async page => (await (await page.request.get(base + '/hoje')).json()).familias
const focused = locator => locator.evaluate(node => node === document.activeElement)

async function post(page, path, data) {
  const response = await page.request.post(base + path, { headers: { Origin: base }, data })
  assert.equal(response.status(), 200)
  return response.json()
}

async function account(browser, nome, colorScheme) {
  const context = await browser.newContext({ viewport: { width: 320, height: 680 }, locale: 'pt-BR', colorScheme })
  const page = await context.newPage()
  page.setDefaultTimeout(8000)
  page.on('pageerror', error => { throw error })
  await post(page, '/cadastro', { nome, email: randomUUID() + '@example.org', senha: randomUUID() })
  await page.goto(base)
  await page.getByText(/ainda não participa/).waitFor()
  await register(page).press('Enter')
  assert.ok(await focused(page.getByLabel('Nome da família')))
  await page.getByText(/abra o link do convite/).waitFor()
  assert.deepEqual(await groups(page), [])
  return page
}

async function profile(page, group) {
  const title = 'Cadastrar cão · ' + group.nome
  const dialog = page.getByRole('dialog', { name: title })
  await dialog.waitFor()
  assert.ok(await focused(dialog.getByRole('heading', { name: title })))
  assert.equal(await dialog.locator('[name=familia]').inputValue(), group.id)
  assert.equal(await dialog.getByLabel('Nascimento').getAttribute('max'), group.hoje)
  assert.ok(await dialog.evaluate(node => node.scrollWidth <= node.clientWidth))
}

async function save(page, name) {
  await page.getByLabel('Nome do cão').fill(name)
  await button(page, 'Salvar cão').click()
  await page.getByRole('heading', { name, exact: true }).waitFor()
}

async function test() {
  const browser = await chromium.launch({ channel: 'chrome' })
  try {
    const ana = await account(browser, 'Ana', 'light')
    await ana.getByLabel('Nome da família').fill('Casa Verde')
    await button(ana, 'Criar família e cadastrar cão').press('Enter')
    await ana.getByText('Família criada.').waitFor()
    const [group] = await groups(ana)
    assert.equal(group.caes.length, 0)
    await profile(ana, group)
    await button(ana, 'Salvar cão').click()
    assert.ok(await focused(ana.getByLabel('Nome do cão')))
    await save(ana, 'Mel')

    // O link abre em outra aba. A prévia não aceita o convite.
    const joao = await account(browser, 'João', 'dark')
    await button(ana, 'Criar convite').click()
    const link = await ana.getByLabel('Link do convite').inputValue()
    const invited = await joao.context().newPage()
    invited.setDefaultTimeout(8000)
    invited.on('pageerror', error => { throw error })
    await invited.goto(link)
    await invited.getByText('Entrar em Casa Verde?').waitFor()
    assert.deepEqual(await groups(joao), [])
    await button(invited, 'Aceitar e cadastrar cão').click()
    await invited.getByText('Convite aceito.').waitFor()
    await profile(invited, group)
    const [joined] = await groups(invited)
    assert.equal(joined.administrador, false)
    assert.equal(joined.caes.length, 1)
    await save(invited, 'Lua')
    await register(invited).click()
    await profile(invited, group)
    await save(invited, 'Bento')

    // Seis pendências e três cães não empurram o cadastro para fora da tela.
    for (let i = 0; i < 6; i++) {
      await post(invited, '/tarefas', {
        familia: group.id, chave: randomUUID().replaceAll('-', ''), cao: joined.caes[0].id,
        titulo: 'Passeio ' + i, inicio: group.hoje + 'T08:00', repeticao: 'unica'
      })
    }
    await invited.reload()
    await invited.locator('.scheduled').nth(5).waitFor()
    assert.equal(await invited.locator('article').count(), 3)
    assert.ok(await register(invited).evaluate(node => node.getBoundingClientRect().bottom <= innerHeight))
    await register(invited).press('Enter')
    await profile(invited, group)
    await invited.keyboard.press('Escape')
    await invited.getByRole('dialog').waitFor({ state: 'hidden' })
    assert.ok(await focused(register(invited)))

    // Ir à segunda família sem percorrer a agenda, os cartões e os gastos da primeira.
    await invited.getByLabel('Nome da família').fill('Casa Violeta')
    await button(invited, 'Criar família').click()
    await invited.getByText('Família criada.').waitFor()
    const [, second] = await groups(invited)
    await button(invited.getByRole('navigation', { name: 'Ir para a família' }), second.nome).press('Enter')
    assert.ok(await focused(invited.getByRole('heading', { name: 'Hoje · Casa Violeta' })))
    await invited.keyboard.press('Tab')
    await invited.keyboard.press('Enter')
    await profile(invited, second)
    await save(invited, 'Sol')
    const [green, violet] = await groups(invited)
    assert.equal(green.caes.length, 3)
    assert.deepEqual(violet.caes.map(dog => dog.nome), ['Sol'])
    assert.deepEqual((await groups(ana)).map(family => family.id), [group.id])
    console.log('Cadastro de cão após criação e convite, membro comum, agenda cheia e duas famílias verificados.')
  } finally {
    await browser.close()
  }
}

test().catch(error => {
  console.error(error)
  process.exitCode = 1
})
