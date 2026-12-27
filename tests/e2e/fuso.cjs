const { chromium } = require('playwright-core')
const { randomUUID } = require('node:crypto')
const assert = require('node:assert/strict')

const base = process.env.BASE_URL || 'http://localhost:8080'
const sp = 'America/Sao_Paulo'
const manaus = 'America/Manaus'
const key = () => randomUUID().replaceAll('-', '')
const button = (scope, name) => scope.getByRole('button', { name, exact: true })
const home = async page => (await (await page.request.get(base + '/hoje')).json()).familias
const zone = (page, name) => page.getByRole('group', { name: 'Família · ' + name })
const current = (box, name) => box.getByText('Fuso atual · ' + name).waitFor()

async function post(page, path, data) {
  const response = await page.request.post(base + path, { headers: { Origin: base }, data })
  assert.equal(response.status(), 200, path)
  return response.json()
}

async function user(browser, nome, colorScheme) {
  const page = await browser.newPage({ viewport: { width: 320, height: 680 }, locale: 'pt-BR', colorScheme })
  page.setDefaultTimeout(10000)
  page.on('pageerror', error => { throw error })
  await post(page, '/cadastro', { nome, email: randomUUID() + '@example.org', senha: randomUUID() })
  return page
}

async function test() {
  const browser = await chromium.launch({ channel: 'chrome' })
  try {
    const ana = await user(browser, 'Ana', 'light')
    const joao = await user(browser, 'João', 'dark')
    await post(ana, '/familias', { nome: 'Casa Verde' })
    const [{ id: familia, hoje }] = await home(ana)
    await post(ana, '/familias', { nome: 'Casa Azul' })
    await post(joao, '/aceitar', await post(ana, '/convidar', { familia }))
    await post(joao, '/caes', { familia, chave: key(), nome: 'Mel' })
    const [{ caes: [{ id: cao }] }] = await home(joao)
    await post(ana, '/tratamentos', {
      familia, cao, chave: key(), titulo: 'Exemplo', dose: '1', unidade: 'mL',
      inicio: hoje + 'T00:30', repeticao: 'diaria', fim: hoje, antecedencia: 15, fuso_anterior: sp
    })
    await post(joao, '/atividades', { familia, chave: key(), tipo: 'passeio', caes: [{ cao }] })
    const [{ caes: [dog] }] = await home(joao)
    const activity = new Date(dog.ultimas[0].instante)
    for (const page of [ana, joao]) {
      await page.goto(base)
      await page.locator('.scheduled').getByText(/00:30/).waitFor()
      await button(page, 'Configurações').press('Enter')
      await current(zone(page, 'Casa Verde'), sp)
      assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth))
    }
    const shared = zone(ana, 'Casa Verde')
    const other = zone(ana, 'Casa Azul')
    const edit = shared.getByLabel('Novo fuso horário')
    const save = button(shared, 'Salvar fuso')
    assert.equal(await joao.locator('#zones form').count(), 0)
    assert.equal(await zone(joao, 'Casa Azul').count(), 0)
    await button(joao, 'Voltar para Hoje').click()
    await button(joao, 'Nova tarefa').click()
    const dialog = joao.getByRole('dialog')
    await dialog.getByLabel('Tarefa').fill('Rascunho')
    await other.getByLabel('Novo fuso horário').fill('UTC')
    await edit.fill('Inexistente')
    await save.click()
    await shared.getByRole('alert').filter({ hasText: 'fuso horário válido' }).waitFor()
    assert.ok(await edit.evaluate(input => input === document.activeElement && input.matches('[aria-invalid=true]')))
    // Simule um reenvio tardio após outro aparelho restabelecer o fuso inicial.
    // A interface deve ler o fuso vigente e renovar a chave para o próximo ajuste.
    await edit.fill('UTC')
    await ana.route('**/familias/fuso', async route => {
      const response = await route.fetch()
      assert.equal(response.status(), 200)
      await post(ana, '/familias/fuso', { familia, chave: key(), fuso_anterior: 'UTC', fuso: sp })
      await route.continue()
    }, { times: 1 })
    await save.click()
    await shared.getByText('Troca de fuso registrada.').waitFor()
    await current(shared, sp)
    assert.equal(await edit.inputValue(), '')
    await edit.fill(manaus)
    const [change] = await Promise.all([ana.waitForResponse(base + '/familias/fuso'), save.press('Enter')])
    assert.equal(change.status(), 200)
    const body = change.request().postDataJSON()
    assert.deepEqual(body, { familia, fuso_anterior: sp, fuso: manaus, chave: body.chave })
    await current(shared, manaus)
    await current(other, sp)
    assert.equal(await other.getByLabel('Novo fuso horário').inputValue(), 'UTC')
    await shared.getByText('Troca de fuso registrada.').waitFor()
    await button(ana, 'Voltar para Hoje').click()

    // O formulário antigo não pode ser interpretado silenciosamente em Manaus.
    const [stale] = await Promise.all([joao.waitForResponse(base + '/tarefas'), button(dialog, 'Salvar tarefa').click()])
    assert.equal(stale.status(), 409)
    assert.equal((await stale.json()).code, 'fuso_alterado')
    await dialog.getByRole('alert').filter({ hasText: 'O fuso da família mudou' }).waitFor()
    assert.equal(await dialog.getByLabel('Tarefa').inputValue(), 'Rascunho')
    await button(dialog, 'Fechar').click()
    await button(joao.getByRole('alertdialog'), 'Descartar').click()

    const end = hoje.split('-').reverse().join('/')
    const localTime = new Intl.DateTimeFormat('pt-BR', { timeZone: manaus, timeStyle: 'short' }).format(activity)
    for (const page of [ana, joao]) {
      const row = page.locator('.scheduled')
      await row.getByText('Diária até ' + end + ' (' + sp + ')', { exact: false }).waitFor()
      assert.match(await row.innerText(), /23:30.*Aviso.*23:15/s)
      await button(page, 'Histórico').click()
      await page.getByRole('dialog').getByText('às ' + localTime + ' · João').waitFor()
      await button(page.getByRole('dialog'), 'Fechar').click()
    }
    await button(joao, 'Configurações').click()
    await current(zone(joao, 'Casa Verde'), manaus)
    await button(ana, 'Configurações').click()
    await edit.fill(sp)
    await save.click()
    await current(zone(joao, 'Casa Verde'), sp)
    await current(shared, sp)
    assert.deepEqual((await home(ana)).map(group => group.fuso), [sp, sp])
    console.log('Fuso em duas famílias, permissões, agenda aberta, fim da série, histórico e atualização remota verificados.')
  } finally {
    await browser.close()
  }
}

test().catch(error => {
  console.error(error)
  process.exitCode = 1
})
