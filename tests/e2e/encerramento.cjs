const { chromium } = require('playwright-core')
const { randomUUID } = require('node:crypto')
const { execFileSync } = require('node:child_process')
const assert = require('node:assert/strict')

const base = process.env.BASE_URL || 'http://localhost:8080'
const key = () => randomUUID().replaceAll('-', '')
const dialog = page => page.getByRole('dialog')
const row = (page, text) => page.locator('.scheduled').filter({ hasText: text }).first()
const close = (page, text) => row(page, text).getByText('Encerrar série').click()
const confirm = page => dialog(page).getByText('Confirmar encerramento')
const review = page => row(page, 'Exemplo').getByText('Revisar dose').click()
const home = async page => (await (await page.request.get(base + '/hoje')).json()).familias[0]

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
    const { familia } = await post(ana, '/familias', { nome: 'Casa Verde' })
    await post(joao, '/aceitar', await post(ana, '/convidar', { familia }))
    for (const nome of ['Mel', 'Lua', 'Bento']) await post(ana, '/caes', { familia, nome, chave: key() })
    const { hoje, caes } = await home(ana)
    const day = offset => new Date(Date.parse(hoje) + offset * 86400000).toISOString().slice(0, 10)
    const task = { familia, cao: caes[0].id, titulo: 'Escovar', repeticao: 'semanal', inicio: day(-1) + 'T08:00' }
    await post(joao, '/tarefas', { ...task, chave: key() })
    await post(ana, '/tarefas', { ...task, chave: key(), inicio: day(-1) + 'T09:00' })
    await post(ana, '/tarefas', { ...task, chave: key(), repeticao: 'unica', titulo: 'Avulsa' })
    await post(ana, '/tratamentos', {
      ...task, chave: key(), titulo: 'Exemplo', dose: '1', unidade: 'mL',
      inicio: day(-1) + 'T23:30', repeticao: 'intervalo', horas: 48, fim: day(3)
    })
    const before = (await home(ana)).agenda
    for (const page of [ana, joao]) {
      await page.goto(base)
      await row(page, 'Avulsa').waitFor()
      assert.equal(await row(page, 'Avulsa').getByText('Encerrar série').count(), 0)
    }
    assert.equal(await row(joao, /Escovar.*09:00/).getByText('Encerrar série').count(), 0)
    const first = /Escovar.*08:00/
    await close(ana, first)
    await dialog(ana).getByText('Cancelar').click()
    assert.deepEqual((await home(ana)).agenda, before)

    // Ambos podem encerrar a série de João. A segunda confirmação perde a disputa.
    for (const page of [ana, joao]) {
      await close(page, first)
      const box = dialog(page)
      assert.match(await box.innerText(), /Casa Verde.*Mel · Escovar.*Semanal.*08:00.*atrasos.*histórico/s)
      assert.ok(await box.evaluate(el => el.scrollWidth <= el.clientWidth))
      assert.ok(await box.locator('h2').evaluate(el => document.activeElement === el))
    }
    await confirm(joao).click()
    await joao.getByText(/Série encerrada\. O histórico/).waitFor()
    await dialog(ana).getByText(/Hoje mudou/).waitFor()
    await confirm(ana).click()
    await dialog(ana).getByText(/já foi encerrada/).waitFor()
    await dialog(ana).getByText('Atualizar Hoje').click()
    await row(ana, first).getByText('Sem lembretes').waitFor()
    assert.equal(await row(ana, first).getByText('Adiar aviso').count(), 0)
    await row(ana, /Escovar.*09:00/).getByText('Adiar aviso').waitFor()
    await row(ana, first).getByText('Concluir').click()
    await dialog(ana).getByText('Confirmar conclusão').click()
    await ana.getByText('Conclusão registrada.').waitFor()

    // Uma reserva anterior ao corte também bloqueia o encerramento.
    await review(joao)
    await dialog(joao).getByText('Vou administrar').click()
    await row(ana, 'Exemplo').getByText(/Dose assumida por João/).waitFor()
    await close(ana, 'Exemplo')
    await dialog(ana).getByText(/A cada 48 h até/).waitFor()
    await confirm(ana).click()
    await dialog(ana).getByText(/João assumiu.*23:30/).waitFor()
    assert.equal(await confirm(ana).count(), 0)
    await review(joao)
    await dialog(joao).getByText('Liberar a dose').click()
    await dialog(joao).getByText('Não administrei, liberar dose').click()
    await joao.getByText(/Liberação registrada/).waitFor()
    await dialog(ana).getByText('Atualizar Hoje').click()
    await row(ana, 'Exemplo').getByText(/Dose assumida/).waitFor({ state: 'detached' })
    await close(ana, 'Exemplo')

    let saved
    await ana.route('**/tarefas/encerrar', async route => {
      const response = await route.fetch()
      assert.equal(response.status(), 200)
      saved = await response.json()
      await route.abort()
    }, { times: 1 })
    await confirm(ana).click()
    await dialog(ana).getByRole('alert').filter({ hasText: 'conexão' }).waitFor()
    const [retry] = await Promise.all([ana.waitForResponse(base + '/tarefas/encerrar'), confirm(ana).click()])
    assert.deepEqual(await retry.json(), saved)
    await row(joao, 'Exemplo').getByText('Sem lembretes').waitFor()
    await review(joao)
    await dialog(joao).getByText('Vou administrar').click()
    await row(joao, 'Exemplo').getByText(/Você assumiu/).waitFor()
    await review(joao)
    await dialog(joao).getByText(/Série encerrada em/).waitFor()
    await dialog(joao).getByText('Confirmar administração').click()
    await joao.getByText('Administração registrada.').waitFor()

    if (process.env.REINICIAR_APP === '1') {
      assert.ok(process.env.COMPOSE_PROJECT_NAME, 'Informe o projeto Compose descartável do teste')
      execFileSync('docker', ['compose', 'restart', 'app'])
      execFileSync('docker', ['compose', 'up', '--wait', '--no-build', '--no-deps', 'app'])
    }
    for (const page of [ana, joao]) {
      await page.reload()
      const { agenda } = await home(page)
      assert.equal(agenda.filter(o => o.encerrada_em && o.conclusao).length, 2)
      assert.equal(agenda.filter(o => !o.conclusao && o.titulo === 'Escovar').length, 2)
      assert.equal(agenda.filter(o => !o.conclusao && o.titulo === 'Exemplo').length, 0)
      await page.locator('article').filter({ hasText: 'Mel' }).getByText('Histórico').click()
      const entries = dialog(page).locator('li')
      await entries.nth(1).waitFor()
      assert.equal(await entries.count(), 2)
      assert.match(await entries.first().innerText(), /Administração registrada.*João.*Exemplo.*23:30/s)
      assert.match(await entries.last().innerText(), /Tarefa concluída.*Ana.*08:00.*Escovar/s)
    }
    console.log('Encerramento de tarefa e tratamento, conflito, reserva, reenvio e histórico verificados.')
  } finally {
    await browser.close()
  }
}

test().catch(error => {
  console.error(error)
  process.exitCode = 1
})
