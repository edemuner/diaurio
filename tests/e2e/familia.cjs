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
  } finally {
    await browser.close()
  }
}

test().catch(error => {
  console.error(error)
  process.exitCode = 1
})
