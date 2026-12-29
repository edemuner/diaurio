const { chromium } = require('playwright-core')
const { randomUUID } = require('node:crypto')
const assert = require('node:assert/strict')

const base = process.env.BASE_URL || 'http://localhost:8080'
const password = randomUUID()
const emails = new WeakMap()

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
  const message = 'Use uma senha de pelo menos 8 caracteres.'
  const submit = async () => {
    await page.keyboard.press('Tab')
    assert.ok(await form.locator('button').evaluate(button => button === document.activeElement))
    const [response] = await Promise.all([
      page.waitForResponse(base + '/cadastro'), page.keyboard.press('Enter')
    ])
    assert.equal(response.request().resourceType(), 'fetch')
    assert.equal(response.request().headers()['content-type'], 'application/json')
    assert.equal(response.headers()['content-type'], 'application/json')
    const result = await response.json()
    assert.deepEqual(result, response.ok() ? { ok: true } : { code: 'senha_curta', field: 'senha', message })
    const id = response.headers()['x-request-id']
    assert.ok(id)
    console.log(response.status(), id)
    return { status: response.status(), id }
  }
  const field = form.locator('[name=senha]')
  await field.fill('á'.repeat(7))
  const invalid = await submit()
  assert.equal(invalid.status, 400)
  await checkField(page, form, 'senha', message)
  await audit(page)
  assert.ok(await form.locator('button').evaluate(button => button.getBoundingClientRect().bottom <= innerHeight))
  assert.equal(await field.inputValue(), '')
  assert.equal(await form.locator('[name=nome]').inputValue(), name)
  assert.equal(await form.locator('[name=email]').inputValue(), email)

  const session = await page.context().newCDPSession(page)
  const { nodes } = await session.send('Accessibility.getFullAXTree')
  await session.detach()
  const focused = nodes.find(node => node.role.value === 'textbox' &&
    node.properties.some(p => p.name === 'focused' && p.value.value))
  assert.equal(focused.name.value, 'Senha (8 a 50 caracteres)')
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
  await form.waitFor({ state: 'detached' })
  await page.getByText('Sair', { exact: true }).waitFor()
  assert.equal(await page.getByRole('alert').count(), 0)
  assert.equal(await page.locator('form[action="/entrar"]').count(), 0)
}

async function account(browser, name, link = base) {
  const context = await browser.newContext({
    viewport: { width: 375, height: 760 }, locale: 'pt-BR', colorScheme: name === 'João' ? 'dark' : 'light'
  })
  const page = await context.newPage()
  page.setDefaultTimeout(8000)
  page.on('pageerror', error => { throw error })
  await page.goto(link)
  await page.evaluate(() => { window.initialDocument = document })
  const email = randomUUID() + '@example.org'
  emails.set(page, email)
  if (link !== base) await page.locator('.info').waitFor()
  const signup = page.locator('form[action="/cadastro"]')
  if (name === 'Ana') {
    await signup.locator('button').click()
    await checkField(page, signup, 'nome', 'Preencha este campo.')
  }
  await signup.locator('[name=nome]').fill(name)
  await signup.locator('[name=email]').fill(email)
  if (name === 'Bia') {
    await signup.locator('[name=senha]').fill(password)
    await signup.locator('button').click()
    await page.getByText('Sair', { exact: true }).waitFor()
  } else {
    await checkSignup(page, signup, name, email)
    const destination = name === 'Ana' ? /ainda não participa/ : 'Entrar em Casa Verde?'
    await page.getByText(destination).waitFor()
    assert.ok(await page.evaluate(() => document === window.initialDocument))
    const state = await (await page.request.get(base + '/hoje')).json()
    assert.equal(state.autenticado, true)
    assert.deepEqual(state.familias, [])
    await page.reload()
    await page.evaluate(() => { window.initialDocument = document })
    await page.getByText(destination).waitFor()
    const restored = await (await page.request.get(base + '/hoje')).json()
    assert.deepEqual(restored, state)
  }
  return page
}

async function routine(ana, joao, bia, group) {
  const open = page => page.getByRole('dialog')
  const card = (page, index) => page.locator('article').nth(index)
  const refresh = async page => {
    await Promise.all([page.waitForResponse(base + '/hoje'), page.getByRole('link', {name: 'DiÁUrio'}).click()])
    await page.waitForFunction(() => !document.querySelector('main').hasAttribute('aria-busy'))
  }
  const save = page => open(page).getByText('Registrar agora').click()
  const close = page => open(page).getByText('Fechar').click()
  const history = (page, i) => card(page, i).getByText('Histórico').click()
  const meals = [100, 120, 135]
  await ana.getByRole('button', {name: 'Registrar para vários'}).click()
  const form = open(ana).locator('form')
  const selection = form.getByRole('checkbox', {name: 'Mel'})
  const prompt = ana.getByRole('alertdialog')
  await selection.uncheck()
  await close(ana)
  await prompt.waitFor()
  await audit(ana)
  assert.equal(await prompt.getByText('Guardar rascunho').isVisible(), false)
  await prompt.getByText('Continuar editando').click()
  assert.equal(await selection.isChecked(), false)
  // Voltar à seleção inicial dispensa a confirmação.
  await selection.check()
  await ana.keyboard.press('Escape')
  await open(ana).waitFor({state: 'hidden'})
  await ana.getByRole('button', {name: 'Registrar para vários'}).click()
  for (const [i, dog] of group.caes.entries()) {
    await form.getByLabel('Porção de ' + dog.nome).fill(String(i ? meals[i] : 0))
  }
  await form.getByLabel('Notas').fill('Teste <refeição>')
  await save(ana)
  await checkField(ana, form, 'gramas_0', 'Informe a porção')
  await form.getByLabel('Porção de Mel').fill('100')
  let lost
  await ana.route('**/atividades', async route => {
    const saved = await route.fetch()
    assert.equal(saved.status(), 200)
    lost = await saved.json()
    await route.abort()
  }, { times: 1 })
  await save(ana)
  await form.getByRole('alert').filter({ hasText: 'conexão' }).waitFor()
  const [retry] = await Promise.all([ana.waitForResponse(base + '/atividades'), save(ana)])
  assert.deepEqual(await retry.json(), lost)
  await ana.getByText('Refeição registrada.').waitFor()
  assert.equal(await ana.locator('dialog[open]').count(), 0)
  // O segundo contexto recebe o evento SSE sem recarregar a página.
  for (const [i, grams] of meals.entries()) {
    await card(joao, i).getByText('Ana · ' + grams + ' g').waitFor()
  }
  await card(joao, 0).getByRole('button', {name: 'Passeio'}).click()
  await save(joao)
  await joao.getByText('Passeio registrado.').waitFor()
  await refresh(ana)
  await history(ana, 0)
  await open(ana).getByText('Teste <refeição>').waitFor()
  const rows = open(ana).locator('li')
  assert.equal(await rows.count(), 2)
  assert.match(await rows.first().innerText(), /Passeio.*\d{2}\/\d{2}\/\d{4} às \d{2}:\d{2} · João/s)
  assert.match(await rows.last().innerText(), /Ana · 100 g/)
  await close(ana)
  const url = base + '/atividades?cao=' + group.caes[0].id
  assert.equal((await bia.request.get(url)).status(), 404)
  assert.equal((await bia.request.post(base + '/atividades', {
    headers: { Origin: base }, data: {
      tipo: 'passeio', familia: group.id, chave: randomUUID().replaceAll('-', ''), caes: [{ cao: group.caes[0].id }]
    }
  })).status(), 404)

  await card(joao, 0).getByRole('button', {name: 'Refeição'}).click()
  await open(joao).getByLabel('Porção de Mel').fill('40')
  await save(joao)
  const warning = open(joao).locator('.warning')
  await warning.waitFor()
  assert.match(await warning.innerText(), /30 minutos.*Mel.*Ana · 100 g/s)
  assert.equal(await warning.evaluate(el => document.activeElement === el), true)
  assert.equal((await (await ana.request.get(url)).json()).atividades.length, 2)
  for (const colorScheme of ['light', 'dark']) {
    await joao.emulateMedia({ colorScheme })
    assert.ok(await open(joao).evaluate(panel => panel.scrollWidth <= panel.clientWidth &&
      document.documentElement.scrollWidth <= innerWidth))
    if (process.env.SCREENSHOT_DIR) {
      await joao.screenshot({ path: process.env.SCREENSHOT_DIR + '/rotina-' + colorScheme + '.png' })
    }
  }
  // Enquanto João revisa, Ana registra outra refeição para o mesmo cão.
  await card(ana, 0).getByRole('button', {name: 'Refeição'}).click()
  await open(ana).getByLabel('Porção de Mel').fill('25')
  await save(ana)
  await open(ana).getByLabel(/Conferi/).check()
  await save(ana)
  await open(ana).waitFor({ state: 'hidden' })
  await open(joao).getByLabel(/Conferi/).check()
  await save(joao)
  await warning.filter({ hasText: 'Ana · 25 g' }).waitFor()
  assert.equal(await open(joao).getByLabel(/Conferi/).isChecked(), false)
  await open(joao).getByLabel(/Conferi/).check()
  await save(joao)
  await joao.getByText('Refeição registrada.').waitFor()
  await history(ana, 0)
  await rows.first().getByText(/João · 40 g/).waitFor()
  assert.equal(await rows.count(), 4)
  await close(ana)
  await ana.getByRole('button', {name: 'Registrar para vários'}).click()
  await form.getByLabel('Atividade').selectOption('passeio')
  await form.getByRole('checkbox', {name: 'Mel'}).uncheck()
  await save(ana)
  await ana.getByText('Passeio registrado.').waitFor()
  assert.equal((await (await ana.request.get(url)).json()).atividades.length, 4)
  for (const i of [1, 2]) {
    await card(ana, i).locator('.latest div').filter({hasText: /Passeio.*Ana/}).waitFor()
  }
  console.log('Refeição, porções, alerta, reenvio, passeios e histórico compartilhado verificados.')
}

async function agenda(ana, joao, bia, group) {
  const dialog = page => page.getByRole('dialog')
  const row = page => page.locator('.scheduled').first()
  const day = offset => new Date(Date.parse(group.hoje) + offset * 86400000).toISOString().slice(0, 10)
  await ana.getByText('Nova tarefa').click()
  const form = dialog(ana).locator('form')
  await form.getByLabel('Tarefa').fill('Escovar o pelo')
  await form.getByRole('combobox', { name: 'Cão' }).selectOption({ label: 'Mel' })
  await form.getByLabel('Responsável').selectOption({ label: 'João' })
  await form.getByLabel('Início').fill(day(-1) + 'T07:45')
  await form.getByLabel('Repetição').selectOption('diaria')
  await form.getByLabel('Último dia').fill(day(2))
  await form.getByLabel('Antecedência').fill('15')
  await form.getByText('Salvar tarefa').click()
  await ana.getByText('Tarefa criada.').waitFor()
  assert.match(await row(ana).innerText(), /Mel · Escovar o pelo.*Diária até \d{2}\/\d{2}\/\d{4} · João.*Atrasada.*07:45.*07:30/s)
  await row(ana).getByText('Adiar aviso').click()
  await form.getByLabel('Novo aviso').fill(day(-1) + 'T08:00')
  await form.getByText('Salvar aviso').click()
  await checkField(ana, form, 'aviso', 'Escolha um horário futuro')
  await ana.keyboard.press('Escape')
  await ana.getByRole('alertdialog').getByText('Continuar editando').click()
  await checkField(ana, form, 'aviso', 'Escolha um horário futuro')
  await form.getByLabel('Novo aviso').fill(day(1) + 'T09:20')
  await form.getByText('Salvar aviso').click()
  await ana.getByText('Aviso adiado.').waitFor()
  await row(joao).getByText(/Aviso adiado/).waitFor()
  await joao.context().grantPermissions([], {origin: base})
  await joao.getByRole('button', {name: 'Configurações'}).click()
  await joao.getByText(/Avisos bloqueados/).waitFor()
  await joao.getByRole('button', {name: 'Voltar para Hoje'}).click()
  await row(joao).waitFor()
  assert.match(await row(joao).innerText(), /07:45.*Aviso adiado.*09:20/s)
  assert.equal((await (await bia.request.get(base + '/hoje')).json()).familias[0].agenda.length, 0)
  for (const page of [ana, joao]) {
    assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth))
    if (process.env.SCREENSHOT_DIR) {
      await page.screenshot({ path: process.env.SCREENSHOT_DIR + '/agenda-' + (page === ana ? 'claro' : 'escuro') + '.png' })
    }
    await row(page).getByText('Concluir').click()
  }
  await dialog(joao).getByText('Confirmar conclusão').click()
  await joao.getByText('Conclusão registrada.').waitFor()
  await dialog(ana).getByText('Confirmar conclusão').click()
  await dialog(ana).getByText(/Conclusão registrada por João/).waitFor()
  await dialog(ana).getByText('Atualizar Hoje').click()
  await ana.getByText('Concluídas hoje (1)').click()
  assert.equal(await ana.locator('.counts strong').last().textContent(), '1')
  await ana.locator('.scheduled').getByText(/Concluída às .*João/).waitFor()
  await ana.locator('article').first().getByText('Histórico').click()
  await dialog(ana).getByText('Tarefa concluída').waitFor()
  assert.match(await dialog(ana).locator('li').first().innerText(), /João.*Prevista para .*07:45.*Escovar o pelo/s)
  assert.equal(await dialog(ana).getByText('Tarefa concluída').count(), 1)
  await dialog(ana).getByText('Fechar').click()
  console.log('Agenda, atribuição, atraso, adiamento, conflito e histórico verificados.')
}

async function medication(ana, joao, bia, group) {
  const dialog = page => page.getByRole('dialog')
  const row = page => page.locator('.scheduled').filter({ hasText: 'Teste M' }).first()
  const review = page => row(page).getByText('Revisar dose').click()
  const card = page => page.locator('article').first()
  const refresh = async page => {
    await Promise.all([page.waitForResponse(base + '/hoje'), page.getByRole('link', {name: 'DiÁUrio'}).click()])
    await page.waitForFunction(() => !document.querySelector('main').hasAttribute('aria-busy'))
  }
  await card(ana).getByText('Medicamento').click()
  const form = dialog(ana).locator('form')
  await form.getByLabel('Medicamento').fill('Teste M')
  await form.getByLabel('Dose').fill('0')
  await form.getByLabel('Unidade').fill('mL')
  await form.getByLabel('Início').fill(group.hoje + 'T00:05')
  await form.getByLabel('Repetição').selectOption('diaria')
  await form.getByLabel('Último dia').fill(group.hoje)
  await form.getByText('Salvar tratamento').click()
  await checkField(ana, form, 'dose', 'Informe uma dose maior')
  await form.getByLabel('Dose').fill('0,125')
  await form.getByText('Salvar tratamento').click()
  await ana.getByText('Tratamento cadastrado.').waitFor()
  await refresh(joao)
  const [result] = await Promise.all([
    ana.waitForResponse(resp => resp.url().startsWith(base + '/doses?')), review(ana), review(joao)
  ])
  assert.equal((await bia.request.get(result.url())).status(), 404)
  for (const page of [ana, joao]) {
    await dialog(page).getByText('Mel · Teste M · 0,125 mL').waitFor()
    await dialog(page).getByText('Sem registro').waitFor()
    await audit(page)
    assert.ok(await dialog(page).evaluate(el => el.scrollWidth <= el.clientWidth &&
      document.documentElement.scrollWidth <= innerWidth))
    if (process.env.SCREENSHOT_DIR) {
      await page.screenshot({ path: process.env.SCREENSHOT_DIR + '/dose-' + (page === ana ? 'claro' : 'escuro') + '.png' })
    }
  }
  const claim = async page => {
    const [response] = await Promise.all([
      page.waitForResponse(base + '/doses'), dialog(page).getByText('Vou administrar').click()
    ])
    return response.status()
  }
  const statuses = await Promise.all([claim(ana), claim(joao)])
  assert.deepEqual([...statuses].sort(), [200, 409])
  const [winner, other, author] = statuses[0] === 200 ? [ana, joao, 'Ana'] : [joao, ana, 'João']
  await dialog(other).getByText(new RegExp('Dose assumida por ' + author)).waitFor()
  await dialog(other).getByText('Atualizar Hoje').click()
  await row(other).getByText(/Dose assumida por/).waitFor()
  await review(other)
  await dialog(other).getByText(/Dose assumida por/).waitFor()
  assert.equal(await dialog(other).locator('form').count(), 0)
  await dialog(other).getByText('Fechar').click()
  await row(winner).getByText(/Você assumiu/).waitFor()
  await refresh(winner)
  await review(winner)
  await dialog(winner).getByLabel('Notas').fill('Registro de teste')
  await dialog(winner).getByText('Fechar').click()
  await winner.getByRole('alertdialog').getByText('Continuar editando').click()
  assert.equal(await dialog(winner).getByLabel('Notas').inputValue(), 'Registro de teste')
  let saved
  await winner.route('**/doses', async route => {
    const response = await route.fetch()
    assert.equal(response.status(), 200)
    saved = await response.json()
    await route.abort()
  }, { times: 1 })
  const confirm = dialog(winner).getByText('Confirmar administração')
  await confirm.click()
  await dialog(winner).getByRole('alert').filter({ hasText: 'conexão' }).waitFor()
  const [retry] = await Promise.all([winner.waitForResponse(base + '/doses'), confirm.click()])
  assert.deepEqual(await retry.json(), saved)
  await winner.getByText('Administração registrada.').waitFor()
  await row(other).getByText(/Concluída às/).waitFor({state: 'attached'})
  assert.equal(await row(other).getByText('Revisar dose').count(), 0)
  await card(other).getByText(new RegExp(author + ' · Teste M · 0,125 mL')).waitFor()
  await card(other).getByText('Histórico').click()
  await dialog(other).getByText('Registro de teste').waitFor()
  assert.equal(await dialog(other).getByText('Administração registrada').count(), 1)
  await dialog(other).getByText('Fechar').click()
  console.log('Tratamento, disputa da dose, retomada e histórico único verificados.')
}

async function expenses(ana, joao, bia, group) {
  const dialog = page => page.getByRole('dialog')
  const total = page => page.locator('.expenses > strong')
  assert.match(await total(ana).innerText(), /R\$\s0,00/)
  await ana.getByText('Nova despesa').click()
  const form = dialog(ana).locator('form')
  assert.equal(await form.getByLabel('Data da compra').inputValue(), group.hoje)
  await form.getByLabel('Categoria').selectOption('Ração')
  await form.getByLabel('Quem pagou').selectOption({ label: 'João' })
  await form.getByLabel('Valor total').fill('1,001')
  const save = form.getByText('Salvar despesa')
  await save.click()
  await checkField(ana, form, 'valor', 'Informe um valor positivo')
  await form.getByLabel('Valor total').fill('90,02')
  await save.click()
  await form.getByText('Selecione pelo menos um cão.').waitFor()
  for (const dog of group.caes) await form.getByLabel(dog.nome).check()
  assert.equal(await form.getByRole('alert').count(), 0)
  if (process.env.SCREENSHOT_DIR) await ana.screenshot({ path: process.env.SCREENSHOT_DIR + '/despesa.png' })

  let operation
  await ana.route('**/despesas', async route => {
    const response = await route.fetch()
    assert.equal(response.status(), 200)
    operation = (await response.json()).operacao
    await route.abort()
  }, { times: 1 })
  await save.click()
  await form.getByRole('alert').filter({ hasText: 'conexão' }).waitFor()
  const [retry] = await Promise.all([ana.waitForResponse(base + '/despesas'), save.click()])
  assert.ok(operation)
  assert.equal((await retry.json()).operacao, operation)
  await ana.getByText(/Despesa registrada em/).waitFor()
  await total(joao).filter({ hasText: /90,02/ }).waitFor()
  assert.match(await total(bia).innerText(), /R\$\s0,00/)
  const query = '/despesas?familia=' + group.id + '&mes=' + group.hoje.slice(0, 7)
  assert.equal((await bia.request.get(base + query)).status(), 404)
  await joao.getByText('Ver gastos').click()
  const report = dialog(joao)
  const row = report.locator('li')
  await row.getByText('Pago por João · Registro de Ana').waitFor()
  assert.equal(await row.count(), 1)
  assert.match(await row.innerText(), /Ração · R\$\s90,02/)
  const dogs = [...group.caes].sort((a, b) => a.id.localeCompare(b.id))
  for (const [i, dog] of dogs.entries()) {
    assert.match(await row.locator('.share').filter({ hasText: dog.nome }).innerText(), i < 2 ? /30,01/ : /30,00/)
  }
  assert.ok(await report.evaluate(el => el.scrollWidth <= el.clientWidth))
  if (process.env.SCREENSHOT_DIR) await joao.screenshot({ path: process.env.SCREENSHOT_DIR + '/gastos.png' })
  await report.getByLabel('Mês da compra').fill('2023-12')
  await report.getByText('Consultar').click()
  await report.getByText('Nenhuma despesa neste mês.').waitFor()
  await report.getByText('Fechar').click()

  await joao.getByText('Nova despesa').click()
  const previous = dialog(joao)
  await previous.getByLabel('Data da compra').fill('2023-12-31')
  await previous.getByLabel('Valor total').fill('3,50')
  await previous.getByLabel('Categoria').selectOption('Petiscos')
  await previous.getByLabel('Mel').check()
  await previous.getByText('Salvar despesa').click()
  await joao.getByText('Despesa registrada em dezembro de 2023.').waitFor()
  assert.match(await total(joao).innerText(), /90,02/)
  await joao.getByText('Ver gastos').click()
  await report.getByText(/Total de/).waitFor()
  await report.getByLabel('Mês da compra').fill('2023-12')
  await report.getByText('Consultar').click()
  await row.locator('.share').filter({ hasText: /Mel.*R\$\s3,50/ }).waitFor()
  assert.match(await row.innerText(), /31\/12\/2023/)
  await report.getByText('Fechar').click()
  console.log('Gastos, rateio, autoria, reenvio, atualização remota e consulta de outro mês verificados.')
}

async function pwa(ana, joao) {
  await joao.evaluate(() => navigator.serviceWorker.ready.then(() => true))
  const session = await joao.context().newCDPSession(joao)
  const {errors, data} = await session.send('Page.getAppManifest')
  assert.deepEqual(errors, [])
  assert.equal(JSON.parse(data).display, 'standalone')
  await session.detach()
  const paths = await joao.evaluate(async () => {
    const name = (await caches.keys()).find(n => n.startsWith('diaurio-static-'))
    return (await (await caches.open(name)).keys()).map(r => new URL(r.url).pathname).sort()
  })
  assert.deepEqual(paths, ['/', '/app.js', '/icone-192.png', '/icone-512.png', '/manifest.webmanifest'])
  await joao.getByText('Nova tarefa').click()
  const dialog = joao.getByRole('dialog')
  const prompt = joao.getByRole('alertdialog')
  await dialog.getByLabel('Tarefa').fill('Rascunho')
  await joao.keyboard.press('Escape')
  await prompt.waitFor()
  await audit(joao)
  await joao.context().setOffline(true)
  await joao.locator('dialog .offline').waitFor()
  await prompt.getByText('Continuar editando').click()
  await dialog.getByText(/Sem conexão/).waitFor()
  assert.ok(await dialog.getByText('Salvar tarefa').isDisabled())
  await ana.getByText('Nova tarefa').click()
  await ana.getByRole('dialog').getByLabel('Tarefa').fill('Atualização remota')
  await ana.getByText('Salvar tarefa').click()
  await ana.getByText('Tarefa criada.').waitFor()
  await joao.context().setOffline(false)
  await dialog.getByText(/Hoje mudou/).waitFor()
  assert.equal(await dialog.getByLabel('Tarefa').inputValue(), 'Rascunho')
  await dialog.getByText('Fechar').click()
  await prompt.getByRole('button', { name: 'Descartar' }).click()
  await joao.getByText(/Atualização remota/).waitFor()
  assert.equal(await joao.getByText(/Rascunho/).count(), 0)
  const tab = await joao.context().newPage()
  await joao.context().setOffline(true)
  await tab.goto(base)
  // Uma aba aberta pelo cache pode informar navigator.onLine mesmo sem alcançar o servidor.
  const warning = tab.locator('#connection .offline')
  await warning.waitFor()
  assert.match(await warning.innerText(), /Sem conexão|Não foi possível atualizar os dados/)
  await tab.getByText('Tentar novamente', { exact: true }).waitFor()
  assert.equal(await tab.locator('article').count(), 0)
  await joao.context().setOffline(false)
  await tab.getByText(/Atualização remota/).waitFor()
  await tab.close()
  console.log('Manifesto, cache estático, recusa de push, SSE, modo offline e reconexão verificados.')
}

async function audit(page) {
  if (!process.env.PILOT_DIR) return
  if (!await page.evaluate(() => !!window.axe)) {
    await page.addScriptTag({ path: require.resolve('axe-core/axe.min.js') })
  }
  const problems = await page.evaluate(async () => {
    const result = await axe.run(document, {runOnly: ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa']})
    return result.violations.map(v => [v.id, v.nodes.map(n => [n.target, n.failureSummary])])
  })
  assert.deepEqual(problems, [])
}

async function exportFamily(ana, joao, bia, group) {
  for (const page of [ana, joao]) {
    await page.emulateMedia({colorScheme: page === ana ? 'light' : 'dark'})
    await page.setViewportSize({width: 320, height: 680})
    await page.evaluate(() => scrollTo(0, 0))
    await audit(page)
    assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth))
    const nav = page.getByRole('navigation', {name: 'Atalhos de Casa Verde'})
    await page.getByRole('button', {name: /Atalhos da família/}).press('Enter')
    assert.ok(await nav.getByRole('button', {name: 'Hoje'}).evaluate(node => node === document.activeElement))
    for (let i = 0; i < 4; i++) await page.keyboard.press('Tab')
    await page.keyboard.press('Enter')
    assert.ok(await page.locator('h2.name').evaluate(node => node === document.activeElement))
    await page.setViewportSize({width: 375, height: 760})
  }
  const url = base + '/exportacao?familia=' + group.id
  assert.equal((await bia.request.get(url)).status(), 404)
  const [download] = await Promise.all([
    joao.waitForEvent('download'), joao.getByRole('button', {name: 'Baixar ZIP'}).click()
  ])
  assert.equal(download.suggestedFilename(), 'diaurio-' + group.hoje + '.zip')
  const response = await ana.request.get(url)
  assert.equal(response.status(), 200)
  assert.equal(response.headers()['cache-control'], 'no-store')
  assert.equal(response.headers()['content-type'], 'application/zip')
  const fs = require('node:fs')
  assert.deepEqual(await response.body(), fs.readFileSync(await download.path()))
  if (process.env.PILOT_DIR) {
    await download.saveAs(process.env.PILOT_DIR + '/antes.zip')
    fs.writeFileSync(process.env.PILOT_DIR + '/conta.json',
      JSON.stringify({email: emails.get(ana), senha: password}), {flag: 'wx', mode: 0o600})
  }
  console.log('Navegação por teclado, exportação e isolamento verificados.')
}

async function test() {
  const browser = await chromium.launch({ channel: 'chrome' })
  try {
    const ana = await account(browser, 'Ana')
    await ana.getByLabel('Nome da família').fill('Casa Verde')
    assert.equal(await ana.locator('form[action="/familias"] [name=fuso]').count(), 0)
    const [creation] = await Promise.all([
      ana.waitForResponse(base + '/familias'), ana.getByText('Criar família').click()
    ])
    assert.deepEqual(creation.request().postDataJSON(), { nome: 'Casa Verde' })
    await ana.getByText('Criar convite').click()
    const link = await ana.getByLabel('Link do convite').inputValue()
    const joao = await account(browser, 'João', link)
    await joao.getByText('Entrar em Casa Verde?').waitFor()
    await joao.getByText('Aceitar convite').click()
    await joao.getByText('Ana', { exact: true }).waitFor()
    await ana.getByText('Voltar às famílias').click()
    await ana.getByText('João', { exact: true }).waitFor()
    const bia = await account(browser, 'Bia', link)
    await bia.getByRole('alert').filter({ hasText: 'Convite indisponível para esta conta. Confira o link ou peça outro convite.' }).waitFor()
    await bia.getByText('Voltar às famílias').click()
    await bia.getByText(/ainda não participa/).waitFor()
    assert.equal(await bia.getByText('Casa Verde').count(), 0)
    await bia.getByLabel('Nome da família').fill('Casa Azul')
    await bia.getByText('Criar família').click()
    await bia.getByText('Cadastrar cão').click()
    await bia.getByLabel('Nome do cão').fill('Sol')
    const [profile] = await Promise.all([
      bia.waitForResponse(base + '/caes'), bia.getByText('Salvar cão').click()
    ])
    assert.equal(profile.request().headers()['content-type'], 'application/json')
    assert.deepEqual(await profile.json(), { ok: true })
    await bia.getByText('Sol', { exact: true }).waitFor()
    assert.equal(await bia.locator('img').count(), 0)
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
      const [saved] = await Promise.all([
        ana.waitForResponse(base + '/caes'), ana.getByText('Salvar cão').click()
      ])
      assert.match(saved.request().headers()['content-type'], /^multipart\/form-data;/)
      assert.deepEqual(await saved.json(), { ok: true })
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
      if (name === 'Mel') {
        const key = await card.locator('[name=chave]').inputValue()
        // A escrita chega ao servidor, mas a resposta se perde.
        await ana.route('**/pesagens', async route => {
          const saved = await route.fetch()
          assert.deepEqual(await saved.json(), { ok: true })
          await route.abort()
        }, { times: 1 })
        await card.getByText('Salvar peso').click()
        await card.getByRole('alert').filter({ hasText: 'conexão' }).waitFor()
        assert.equal(await card.locator('[name=chave]').inputValue(), key)
        assert.equal(await card.getByLabel('Peso (kg)').inputValue(), '9,125')
        // A chave já foi gravada. Enviar outro valor deve orientar a conferir a pesagem.
        await card.getByLabel('Peso (kg)').fill('10')
        const [conflict] = await Promise.all([
          ana.waitForResponse(base + '/pesagens'), card.getByText('Salvar peso').click()
        ])
        assert.equal(conflict.status(), 409)
        assert.equal((await conflict.json()).code, 'chave_reutilizada')
        await card.getByRole('alert').filter({ hasText: 'Confira a pesagem em Hoje' }).waitFor()
        await card.getByLabel('Peso (kg)').fill('9,125')
      }
      if (name === 'Lua') {
        await ana.route('**/hoje', route => route.abort(), { times: 1 })
      }
      await card.getByText('Salvar peso').click()
      if (name === 'Lua') {
        await ana.getByText('Pesagem registrada.').waitFor()
        await ana.getByText('Tentar novamente').click()
      }
      await card.getByText('9,125 kg').waitFor()
    }
    await joao.getByRole('link', {name: 'DiÁUrio'}).click()
    await joao.locator('article').last().waitFor()
    await joao.locator('article').first().getByText('Ver perfil').click()
    await joao.getByText('Teste <texto> & "aspas"').waitFor()
    const first = joao.locator('article').first()
    const photo = await first.locator('img').getAttribute('src')
    const data = await first.locator('form').evaluate(form => Object.fromEntries(new FormData(form)))
    const send = (page, peso) => page.request.post(base + '/pesagens', {
      data: { ...data, data: '2021-01-01', peso }, headers: { Origin: base }, maxRedirects: 0
    }).then(response => response.status())
    assert.equal((await bia.request.get(base + photo)).status(), 404)
    assert.equal(await send(bia, '5'), 404)
    assert.deepEqual(await Promise.all([send(joao, '5'), send(joao, '5')]), [200, 200])
    assert.equal(await send(joao, '6'), 409)
    const [updated] = await Promise.all([
      joao.waitForResponse(base + '/hoje'), joao.getByRole('link', {name: 'DiÁUrio'}).click()
    ])
    const { familias } = await updated.json()
    assert.equal(familias.length, 1)
    assert.equal(familias[0].caes.length, 3)
    assert.ok(familias[0].caes.every(dog => dog.peso === '9,125' && dog.foto))
    await joao.waitForFunction(() => !document.querySelector('main').hasAttribute('aria-busy'))
    for (const colorScheme of ['light', 'dark']) {
      await joao.emulateMedia({ colorScheme })
      await joao.waitForFunction(() => [...document.images].every(img => img.complete))
      assert.equal(await joao.locator('article').count(), 3)
      assert.equal(await joao.getByText('9,125 kg').count(), 3)
      assert.equal(await joao.locator('article').filter({ hasText: /anos/ }).count(), 3)
      assert.ok(await joao.evaluate(() => document.documentElement.scrollWidth <= innerWidth &&
        [...document.images].every(img => img.naturalWidth > 0)))
    }
    // O aviso de revisão deve atualizar a outra conta sem recarregar a página.
    let anterior = familias[0].fuso
    assert.equal(anterior, 'America/Sao_Paulo')
    for (const fuso of ['America/Manaus', 'America/Sao_Paulo']) {
      const response = await ana.request.post(base + '/familias/fuso', {
        headers: { Origin: base },
        data: { familia: familias[0].id, chave: randomUUID().replaceAll('-', ''), fuso_anterior: anterior, fuso }
      })
      assert.equal(response.status(), 200)
      await joao.waitForFunction(zone => document.querySelector('.name + small')?.textContent === zone, fuso)
      anterior = fuso
    }
    console.log('Fuso atualizado na segunda conta pelo fluxo de eventos.')
    await routine(ana, joao, bia, familias[0])
    await agenda(ana, joao, bia, familias[0])
    await medication(ana, joao, bia, familias[0])
    await expenses(ana, joao, bia, familias[0])
    await pwa(ana, joao)
    await exportFamily(ana, joao, bia, familias[0])
    await joao.getByText('Sair').click()
    await joao.getByText('Primeiro acesso').waitFor()
    assert.equal((await joao.request.get(base + photo)).status(), 401)
    assert.deepEqual(await (await joao.request.get(base + '/hoje')).json(), { autenticado: false, familias: [] })
    await bia.context().clearCookies()
    await bia.getByText('Criar convite').click()
    await bia.getByRole('alert').filter({ hasText: 'Entre novamente' }).waitFor()
    assert.equal(await bia.locator('article').count(), 0)
    for (const page of [ana, joao, bia]) {
      assert.equal(await page.evaluate(() => document === window.initialDocument), true)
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
