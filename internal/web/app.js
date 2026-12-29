const main = document.querySelector('#content')
const logout = document.querySelector('body > header form')
const clone = id => document.getElementById(id).content.cloneNode(true)

function element(tag, text) {
  const node = document.createElement(tag)
  node.textContent = text
  return node
}

const notices = {
  error: ['×', 'Erro'],
  warning: ['!', 'Atenção'],
  success: ['✓', 'Sucesso'],
  info: ['i', 'Informação']
}

function notice(type, message) {
  const node = clone('notice').firstElementChild
  const [icon, title] = notices[type]
  node.classList.add(type)
  node.setAttribute('role', type === 'error' ? 'alert' : 'status')
  node.querySelector('.icon').textContent = icon
  node.querySelector('strong').textContent = title
  node.querySelector('.message').textContent = message
  return node
}

function clearError(scope) {
  const field = scope.querySelector('[aria-invalid]')
  field?.removeAttribute('aria-invalid')
  field?.removeAttribute('aria-describedby')
  scope.querySelector('.error')?.remove()
}

function beginAttempt(form) {
  // Na tela de acesso, entrar e criar conta compartilham um único erro.
  const access = form.matches('[action="/entrar"], [action="/cadastro"]')
  clearError(access ? main : form)
}

function showError(form, message, name) {
  const previous = document.querySelector('[aria-invalid]')
  if (previous) clearError(previous.form)
  clearError(form)
  const alert = notice('error', message)
  const field = name === 'caes' ? form.querySelector('[name=caes]') : name && form.elements.namedItem(name)
  if (!field?.closest('label')) {
    form.querySelector('button').before(alert)
    alert.focus()
    return
  }
  alert.id = 'field-error'
  field.closest('label').after(alert)
  field.setAttribute('aria-invalid', 'true')
  field.setAttribute('aria-describedby', alert.id)
  field.focus()
  field.scrollIntoView({block: 'center'})
}

document.addEventListener('input', ({target}) => {
  if (target.matches('[aria-invalid]') || target.form?.querySelector('.error:not(#field-error)')) {
    clearError(target.form)
  }
})
document.addEventListener('invalid', event => {
  const field = event.target
  event.preventDefault()
  if (field !== field.form.querySelector(':invalid')) return
  beginAttempt(field.form)
  let message = 'Preencha este campo.'
  if (field.validity.typeMismatch) message = 'Informe um e-mail válido.'
  if (field.validity.rangeOverflow || field.validity.badInput) message = 'Informe uma data válida até hoje.'
  if (field.type === 'number' && !field.validity.valueMissing) message = 'Informe um número inteiro.'
  if (field.type === 'month') message = 'Escolha um mês até o mês atual.'
  if (field.type === 'datetime-local' && field.validity.badInput) message = 'Informe uma data e hora válidas.'
  showError(field.form, message, field.name)
}, true)

function account(message) {
  dogDrafts.clear()
  stopSync()
  logout.hidden = true
  main.replaceChildren(clone('account'))
  if (sessionStorage.getItem('convite')) {
    main.prepend(notice('info', 'Entre ou crie sua conta para conferir o convite.'))
  }
  if (message) {
    main.querySelector('form').before(message)
    message.focus()
  }
}

function key() {
  return crypto.randomUUID().replaceAll('-', '')
}

const kinds = {refeicao: 'Refeição', passeio: 'Passeio', medicamento: 'Última dose'}

// O servidor inclui o deslocamento do fuso da família em cada instante.
function describe(activity, today) {
  if (!activity) return 'Sem registro'
  const day = activity.instante.slice(0, 10)
  const date = day === today ? 'Hoje' : day.split('-').reverse().join('/')
  const grams = activity.gramas ? ' · ' + activity.gramas + ' g' : ''
  const dose = activity.dose ? ' · ' + doseLabel(activity) : ''
  return date + ' às ' + activity.instante.slice(11, 16) + ' · ' + activity.autor + grams + dose
}

// Tarefas, atividades e despesas já abrem com alguns campos preenchidos.
const initialValues = new WeakMap()
const fieldValue = field => field.type === 'checkbox' ? field.checked : field.value
const editableFields = 'input:not([type=hidden]), select, textarea'

function rememberValues(form) {
  for (const field of form.querySelectorAll(editableFields)) initialValues.set(field, fieldValue(field))
}

function hasChanges(form) {
  return Array.from(form.querySelectorAll(editableFields)).some(field => {
    const initial = initialValues.get(field) ?? (field.type === 'checkbox' ? false : '')
    return field.validity.badInput || fieldValue(field) !== initial
  })
}

function requestClose(dialog) {
  if (main.hasAttribute('aria-busy')) return
  const form = dialog.querySelector('form[method=post]')
  if (!form || !hasChanges(form)) return dialog.close()

  const prompt = clone('confirmClose').firstElementChild
  const [resume, keep, discard] = prompt.querySelectorAll('button')
  resume.onclick = () => prompt.close()
  if (form.matches('[action="/caes"]')) {
    prompt.querySelector('p').textContent = 'Você pode retomar o cadastro nesta aba. Se descartar, perderá o rascunho e a foto.'
    keep.hidden = false
    keep.onclick = () => {
      dogDrafts.set(form.elements.familia.value, {user: snapshot.usuario, form})
      prompt.close()
      dialog.close()
    }
  }
  discard.onclick = () => {
    prompt.close()
    dialog.close()
  }
  prompt.onclose = () => prompt.remove()
  dialog.append(prompt)
  prompt.showModal()
}

function panel(title) {
  const dialog = clone('panel').firstElementChild
  dialog.querySelector('h2').textContent = title
  dialog.querySelector('button').onclick = () => requestClose(dialog)
  dialog.oncancel = event => {
    event.preventDefault()
    requestClose(dialog)
  }
  dialog.onclose = () => {
    dialog.remove()
    if (pending) refresh()
  }
  main.append(dialog)
  dialog.showModal()
  dialog.querySelector('h2').focus()
  return dialog
}

async function historyPanel(dog) {
  const dialog = panel('Histórico de ' + dog.nome)
  const list = element('ol', '')
  list.className = 'entries'
  const more = element('button', 'Carregar anteriores')
  dialog.append(list, more)
  let before = ''
  async function load() {
    dialog.querySelector('.error')?.remove()
    more.textContent = 'Carregando…'
    try {
      const page = await api('/atividades?' + new URLSearchParams({cao: dog.id, antes: before}))
      const start = list.children.length
      for (const item of page.atividades) {
        const row = element('li', '')
        row.append(element('strong', item.dose ? 'Administração registrada' : kinds[item.tipo] || 'Tarefa concluída'), describe(item))
        if (item.prevista) row.append(element('span', 'Prevista para ' + dateTime(item.prevista)))
        if (item.notas) row.append(element('span', item.notas))
        list.append(row)
      }
      if (!list.children.length) list.after(element('p', 'Ainda não há registros.'))
      if (start && list.children[start]) {
        list.children[start].tabIndex = -1
        list.children[start].focus()
      }
      before = page.antes
      more.hidden = !before
      more.textContent = 'Carregar anteriores'
    } catch (error) {
      if (error.status === 401) return account(notice('error', error.message))
      const alert = notice('error', error.message)
      more.before(alert)
      alert.focus()
      more.textContent = 'Tentar novamente'
    }
  }
  more.onclick = () => perform(load)
  await load()
}

function activityPanel(group, dog, kind = 'refeicao') {
  const title = dog ? kinds[kind] + ' · ' + dog.nome : 'Registrar para vários'
  const dialog = panel(title)
  const form = clone('activity').firstElementChild
  dialog.append(form)
  const type = form.elements.tipo
  type.value = kind
  type.closest('label').hidden = !!dog
  const review = form.querySelector('.review')
  const choices = form.querySelector('.choices')
  const dogs = dog ? [dog] : group.caes
  const id = key()
  const rows = dogs.map(item => {
    const row = clone('choice').firstElementChild
    const [check, grams] = row.querySelectorAll('input')
    row.querySelector('span').textContent = item.nome
    check.checked = true
    check.closest('label').hidden = !!dog
    grams.setAttribute('aria-label', 'Porção de ' + item.nome + ' (g)')
    choices.append(row)
    return {item, row, check, grams}
  })

  function update() {
    clearError(form)
    review.replaceChildren()
    let index = 0
    for (const {item, row, check, grams} of rows) {
      const last = item.ultimas.find(a => a.tipo === type.value)
      row.querySelector('small').textContent = 'Último registro · ' + describe(last, group.hoje)
      grams.disabled = !check.checked || type.value !== 'refeicao'
      grams.closest('label').hidden = grams.disabled
      grams.name = grams.disabled ? '' : 'gramas_' + index++
    }
  }
  choices.onchange = event => {
    if (event.target.type === 'checkbox') update()
  }
  type.onchange = update
  update()
  rememberValues(form)

  function warn(error) {
    const lines = [error.message]
    for (const last of error.recentes) {
      const {item, row} = rows.find(r => r.item.id === last.cao)
      lines.push(item.nome + ' · ' + describe(last))
      row.querySelector('small').textContent = 'Último registro · ' + describe(last)
    }
    const warning = notice('warning', lines.join('\n'))
    const label = element('label', 'Conferi e quero registrar outra refeição.')
    label.className = 'check'
    const confirm = document.createElement('input')
    confirm.type = 'checkbox'
    confirm.name = 'confirmacao'
    confirm.required = true
    label.prepend(confirm)
    review.replaceChildren(warning, label)
    warning.focus()
  }

  form.onsubmit = event => {
    event.preventDefault()
    event.stopPropagation()
    perform(async () => {
      clearError(form)
      const caes = []
      for (const {item, check, grams} of rows) {
        if (!check.checked) continue
        const entry = {cao: item.id}
        if (type.value === 'refeicao') {
          if (!/^[0-9]+$/.test(grams.value) || Number(grams.value) > 2147483647) {
            return showError(form, 'Informe a porção em gramas inteiras, acima de zero.', grams.name)
          }
          entry.gramas = Number(grams.value)
          if (form.elements.confirmacao?.checked) entry.confirmar = recent.get(item.id)
        }
        caes.push(entry)
      }
      const button = form.querySelector('button')
      button.textContent = 'Registrando…'
      choices.inert = true
      type.disabled = true
      try {
        await api('/atividades', {familia: group.id, chave: id, tipo: type.value, notas: form.elements.notas.value, caes})
      } catch (error) {
        if (error.status === 401) return account(notice('error', error.message))
        if (error.recentes) {
          recent = new Map(error.recentes.map(a => [a.cao, a.id]))
          return warn(error)
        }
        choices.inert = false
        return showError(form, error.message, error.field)
      } finally {
        choices.inert = false
        type.disabled = false
        button.textContent = 'Registrar agora'
      }
      dialog.close()
      await home(type.value === 'refeicao' ? 'Refeição registrada.' : 'Passeio registrado.')
    })
  }
  let recent = new Map()
}

function dogCard(dog, group) {
  const today = group.hoje
  const card = clone('dog')
  const img = card.querySelector('img')
  if (dog.foto) {
    img.alt = 'Foto de ' + dog.nome
    img.src = '/caes/' + dog.id + '/foto'
  } else {
    img.remove()
  }
  card.querySelector('h3').textContent = dog.nome
  card.querySelector('.age').textContent = dog.idade || 'Idade desconhecida'
  const weight = card.querySelector('.weight')
  if (dog.peso) weight.append(element('strong', dog.peso + ' kg'), ' · ' + dog.data)
  else weight.textContent = 'Sem pesagem'

  for (const [kind, title] of Object.entries(kinds)) {
    const last = dog.ultimas.find(a => a.tipo === kind)
    const row = element('div', '')
    row.append(element('strong', title), describe(last, today))
    card.querySelector('.latest').append(row)
  }
  card.querySelector('.meal').onclick = () => activityPanel(group, dog, 'refeicao')
  card.querySelector('.walk').onclick = () => activityPanel(group, dog, 'passeio')
  card.querySelector('.medicine').onclick = () => newTask(group, dog)
  card.querySelector('.history').onclick = () => perform(() => historyPanel(dog))
  const profile = card.querySelector('dl')
  for (const [label, value] of [
    ['Nascimento', dog.nascimento], ['Raça', dog.raca], ['Sexo', dog.sexo],
    ['Castração', dog.castrado], ['Alergias', dog.alergias || 'Sem informação'],
    ['Condições', dog.condicoes || 'Sem informação'],
    ['Restrições alimentares', dog.restricoes || 'Sem informação'], ['Notas', dog.notas]
  ]) {
    if (value) profile.append(element('dt', label), element('dd', value))
  }
  const fields = card.querySelector('form').elements
  fields.cao.value = dog.id
  fields.chave.value = key()
  fields.data.max = today
  fields.data.value = today
  return card
}

function dateTime(iso, today) {
  const date = iso.slice(0, 10)
  return (date === today ? 'Hoje' : date.split('-').reverse().join('/')) + ' às ' + iso.slice(11, 16)
}

function newTask(group, patient) {
  const dialog = panel(patient ? 'Novo tratamento' : 'Nova tarefa')
  const form = clone('task').firstElementChild
  dialog.append(form)
  const fields = form.elements
  form.querySelector('small').textContent = 'Horários em ' + group.fuso
  form.dataset.zone = group.fuso
  fields.familia.value = group.id
  fields.chave.value = key()
  for (const dog of group.caes) fields.cao.add(new Option(dog.nome, dog.id))
  for (const person of group.membros) fields.responsavel.add(new Option(person.nome, person.id))
  if (patient) {
    form.action = '/tratamentos'
    fields.titulo.closest('label').replaceWith(clone('treatment'))
    fields.cao.value = patient.id
    fields.horas.value = ''
    form.querySelector('button').textContent = 'Salvar tratamento'
  } else {
    fields.inicio.value = group.hoje + 'T08:00'
  }
  fields.repeticao.onchange = () => {
    clearError(form)
    fields.horas.disabled = fields.repeticao.value !== 'intervalo'
    fields.fim.disabled = fields.repeticao.value === 'unica'
    for (const input of [fields.horas, fields.fim]) input.closest('label').hidden = input.disabled
  }
  fields.repeticao.onchange()
  rememberValues(form)
}

function taskAction(group, item, title, action) {
  const delay = action === 'adiar'
  const dialog = panel(delay ? 'Adiar aviso' : 'Concluir tarefa')
  const form = clone('occurrence').firstElementChild
  dialog.append(element('strong', title), element('p', 'Prevista para ' + dateTime(item.prevista)), form)
  const fields = form.elements
  fields.familia.value = group.id
  fields.chave.value = key()
  fields.ocorrencia.value = item.id
  fields.versao.value = item.versao
  fields.acao.value = action
  if (delay) form.dataset.zone = group.fuso
  fields.aviso.disabled = !delay
  fields.aviso.closest('label').hidden = !delay
  form.querySelector('p').textContent = delay
    ? 'Aviso atual em ' + group.fuso + ' · ' + dateTime(item.aviso) + '. Só este aviso será alterado.'
    : item.encerrada_em ? 'Série encerrada. Confirme apenas se realizou esta tarefa.'
    : 'Confirme depois de realizar a tarefa. As outras ocorrências continuam na agenda.'
  form.querySelector('button').textContent = delay ? 'Salvar aviso' : 'Confirmar conclusão'
}

function closeSeries(group, item, title, rule) {
  const dialog = panel('Encerrar série?')
  dialog.querySelector('button').textContent = 'Cancelar'
  const form = clone('closeSeries').firstElementChild
  form.elements.familia.value = group.id
  form.elements.chave.value = key()
  form.elements.tarefa.value = item.tarefa
  dialog.append(element('small', group.nome + (item.dose ? ' · Tratamento' : ' · Tarefa')),
    element('h3', title), element('div', rule + (item.responsavel ? ' · ' + item.responsavel : '')),
    element('small', 'Série ' + item.tarefa.slice(0, 8) + ' · ' +
      dateTime(item.prevista) + ' (' + group.fuso + ')'), form)
}

function doseLabel(item) {
  return (item.medicamento || item.titulo) + ' · ' + item.dose.replace('.', ',') + ' ' + item.unidade
}

function doseState(item) {
  if (item.conclusao) return 'Administração registrada por ' + item.autor + ' em ' + dateTime(item.conclusao)
  if (item.minha) return 'Você assumiu esta dose. A confirmação está pendente.'
  if (item.assumida_por) return 'Dose assumida por ' + item.assumida_por + '. Confira com essa pessoa antes de agir.'
  return 'Ninguém assumiu esta dose.'
}

async function reviewDose(group, id) {
  const dialog = panel('Revisar dose')
  const loading = element('p', 'Consultando o registro…')
  dialog.append(loading)
  let data
  try {
    data = await api('/doses?' + new URLSearchParams({ocorrencia: id}))
  } catch (error) {
    if (error.status === 401) return account(notice('error', error.message))
    const alert = notice('error', error.message)
    loading.replaceWith(alert)
    return alert.focus()
  }
  const item = data.atual
  loading.replaceWith(element('h3', data.nome_cao + ' · ' + doseLabel(item)),
    element('p', 'Prevista para ' + dateTime(item.prevista) + ' · ' + group.fuso),
    element('strong', 'Última administração deste medicamento'),
    element('p', describe(data.ultima)),
    notice(item.assumida_por ? 'warning' : 'info', doseState(item)))
  if (item.encerrada_em) dialog.append(element('strong', 'Série encerrada em ' + dateTime(item.encerrada_em)))
  if (item.conclusao || (item.assumida_por && !item.minha)) return

  function action(kind, label) {
    const form = clone('dose').firstElementChild
    const fields = form.elements
    fields.familia.value = group.id
    fields.chave.value = key()
    fields.ocorrencia.value = item.id
    fields.versao.value = item.versao
    fields.acao.value = kind
    form.querySelector('button').textContent = label
    return form
  }
  if (!item.minha) {
    dialog.append(element('p', 'Aguarde a confirmação de que a dose ficou com você antes de administrar.'),
      action('assumir', 'Vou administrar'))
    return
  }
  const confirm = action('confirmar', 'Confirmar administração')
  const notes = element('label', 'Notas (opcional)')
  notes.append(document.createElement('textarea'))
  notes.lastChild.name = 'notas'
  confirm.prepend(notes)
  const release = element('details', '')
  release.append(element('summary', 'Liberar a dose'),
    element('p', 'Só libere se tiver certeza de que a dose não foi administrada.'),
    action('liberar', 'Não administrei, liberar dose'))
  dialog.append(element('p', 'Confirme somente depois de administrar. Em caso de dúvida, mantenha a dose assumida e confira com a família.'),
    confirm, release)
}

function schedule(view, group) {
  const box = view.querySelector('.agenda')
  if (!group.caes.length) {
    box.remove()
    return
  }
  box.querySelector('button').onclick = () => newTask(group)
  const dogs = new Map(group.caes.map(dog => [dog.id, dog.nome]))
  const pending = [], future = [], done = []
  let late = 0
  const repeat = {unica: 'Única', diaria: 'Diária', semanal: 'Semanal'}
  for (const item of group.agenda) {
    const row = element('div', '')
    row.className = 'scheduled'
    const title = dogs.get(item.cao) + ' · ' + (item.dose ? doseLabel(item) : item.titulo)
    const date = dateTime(item.prevista, group.hoje)
    let rule = repeat[item.repeticao] || 'A cada ' + item.horas + ' h'
    if (item.fim) {
      rule += ' até ' + item.fim.split('-').reverse().join('/')
      if (item.fuso_original !== group.fuso) rule += ' (' + item.fuso_original + ')'
    }
    row.append(element('strong', title), element('small', rule + ' · ' + (item.responsavel || 'Sem atribuição')))
    if (item.encerrada_em) row.append(element('strong', 'Série encerrada em ' + dateTime(item.encerrada_em)))
    if (item.conclusao) {
      row.append(element('span', 'Prevista para ' + date),
        element('strong', 'Concluída às ' + item.conclusao.slice(11, 16) + ' · ' + item.autor))
      done.push(row)
      continue
    }
    const overdue = item.estado === 'atrasada'
    if (overdue) {
      late++
      row.classList.add('warning')
    }
    row.append(element('span', (overdue ? 'Atrasada · ' : '') + date))
    row.append(element('small', item.encerrada_em ? 'Sem lembretes'
      : (item.adiado ? 'Aviso adiado · ' : 'Aviso · ') + dateTime(item.aviso, group.hoje)))
    if (item.assumida_por) row.append(element('strong', doseState(item)))
    const buttons = element('div', '')
    buttons.className = 'actions'
    if (!item.encerrada_em) {
      const delay = element('button', 'Adiar aviso')
      delay.className = 'secondary'
      delay.onclick = () => taskAction(group, item, title, 'adiar')
      buttons.append(delay)
    }
    const complete = element('button', item.dose ? 'Revisar dose' : 'Concluir')
    complete.onclick = item.dose
      ? () => perform(() => reviewDose(group, item.id))
      : () => taskAction(group, item, title, 'concluir')
    buttons.append(complete)
    if (item.pode_encerrar) {
      const close = element('button', 'Encerrar série')
      close.className = 'secondary'
      close.setAttribute('aria-label', 'Encerrar série de ' + title + ' · ' + rule + ' · ' + date)
      close.onclick = () => closeSeries(group, item, title, rule)
      buttons.append(close)
    }
    row.append(buttons)
    if (!item.assumida_por && item.prevista.slice(0, 10) > group.hoje) future.push(row)
    else pending.push(row)
  }
  const summary = box.querySelector('p')
  if (!group.agenda.length) summary.textContent = 'Nenhuma tarefa na agenda.'
  else {
    summary.className = 'counts'
    for (const [label, total] of [['Atrasadas', late], ['Pendentes', pending.length - late], ['Concluídas', done.length]]) {
      const count = element('span', label)
      count.append(element('strong', total))
      summary.append(count)
    }
  }
  box.append(...pending)
  for (const [title, rows] of [['Próximos dias', future], ['Concluídas hoje', done]]) {
    if (!rows.length) continue
    const section = document.createElement('details')
    section.append(element('summary', title + ' (' + rows.length + ')'), ...rows)
    box.append(section)
  }
}

const brl = new Intl.NumberFormat('pt-BR', { style: 'currency', currency: 'BRL' })
const reais = cents => brl.format(cents / 100)
const monthLabel = new Intl.DateTimeFormat('pt-BR', { month: 'long', year: 'numeric', timeZone: 'UTC' })
const monthName = month => monthLabel.format(new Date(month + '-01T00:00:00Z'))

function newExpense(group) {
  const dialog = panel('Nova despesa')
  const form = clone('expense').firstElementChild
  dialog.append(form)
  const fields = form.elements
  fields.familia.value = group.id
  fields.chave.value = key()
  fields.data.max = fields.data.value = group.hoje
  for (const person of group.membros) fields.pagador.add(new Option(person.nome, person.id))
  fields.pagador.value = snapshot.usuario
  const choices = form.querySelector('fieldset')
  for (const dog of group.caes) {
    const label = element('label', dog.nome)
    label.className = 'check'
    const check = document.createElement('input')
    check.type = 'checkbox'
    check.name = 'caes'
    check.value = dog.id
    check.checked = group.caes.length === 1
    label.prepend(check)
    choices.append(label)
  }
  choices.onchange = () => clearError(form)
  rememberValues(form)
}

async function expensesPanel(group) {
  const dialog = panel('Gastos')
  const view = clone('month')
  const form = view.querySelector('form')
  const month = form.elements.mes
  month.max = month.value = group.hoje.slice(0, 7)
  const report = view.querySelector('.report')
  const dogs = new Map(group.caes.map(dog => [dog.id, dog.nome]))
  dialog.append(view)
  async function load() {
    clearError(form)
    const mes = month.value
    report.replaceChildren(element('p', 'Consultando gastos…'))
    try {
      const data = await api('/despesas?' + new URLSearchParams({familia: group.id, mes}))
      const list = element('ol', '')
      list.className = 'entries'
      for (const item of data.despesas) {
        const row = element('li', '')
        row.append(element('strong', item.categoria + ' · ' + reais(item.centavos)),
          item.data.split('-').reverse().join('/'),
          element('span', 'Pago por ' + item.pagador + ' · Registro de ' + item.autor))
        for (const share of item.rateios) {
          const line = element('div', '')
          line.className = 'share'
          line.append(element('span', dogs.get(share.cao)), element('span', reais(share.centavos)))
          row.append(line)
        }
        list.append(row)
      }
      const total = element('p', 'Total de ' + monthName(mes))
      total.append(element('strong', reais(data.total_centavos)))
      report.replaceChildren(total, list.children.length ? list : element('p', 'Nenhuma despesa neste mês.'))
    } catch (error) {
      if (error.status === 401) return account(notice('error', error.message))
      report.replaceChildren()
      showError(form, error.message, error.field)
    }
  }
  form.onsubmit = event => {
    event.preventDefault()
    event.stopPropagation()
    perform(load)
  }
  await load()
}

function expenses(view, group) {
  const box = view.querySelector('.expenses')
  if (!group.caes.length) return box.remove()
  box.querySelector('h3').textContent = 'Gastos de ' + monthName(group.hoje.slice(0, 7))
  box.querySelector('strong').textContent = reais(group.gastos_centavos)
  box.querySelector('.add').onclick = () => newExpense(group)
  box.querySelector('.list').onclick = () => perform(() => expensesPanel(group))
}

async function download(group, box) {
  const status = box.querySelector('[role=status]')
  status.textContent = 'Preparando arquivo…'
  try {
    const response = await fetch('/exportacao?' + new URLSearchParams({familia: group.id}), {
      signal: AbortSignal.timeout(120000)
    })
    if (response.status === 401) return account(notice('error', 'Entre novamente.'))
    if (!response.ok) {
      status.textContent = (await response.json()).message
      return
    }
    const blob = await response.blob()
    if (blob.type !== 'application/zip') throw new Error()
    const link = document.createElement('a')
    link.href = URL.createObjectURL(blob)
    link.download = 'diaurio-' + group.hoje + '.zip'
    link.click()
    setTimeout(() => URL.revokeObjectURL(link.href), 60000)
    status.textContent = 'Arquivo pronto. Confira os downloads do aparelho.'
  } catch (error) {
    if (error.name === 'TimeoutError') {
      status.textContent = 'O download excedeu dois minutos. Tente baixar o arquivo novamente.'
      return
    }
    status.textContent = 'Não foi possível baixar o arquivo. Confira a conexão e tente novamente.'
  }
}

function navigation(view, group) {
  const nav = view.querySelector('nav')
  nav.setAttribute('aria-label', 'Atalhos de ' + group.nome)
  view.querySelector('.shortcuts').onclick = () => {
    nav.querySelector('button').focus()
    nav.scrollIntoView({block: 'end'})
  }
  for (const [title, selector] of [
    ['Hoje', 'h2'], ['Cães', '.dogs'], ['Agenda', '.agenda h3'],
    ['Gastos', '.expenses h3'], ['Mais', '.name']
  ]) {
    const target = view.querySelector(selector)
    if (!target) continue
    target.tabIndex = -1
    const button = element('button', title)
    button.className = 'secondary'
    button.onclick = () => {
      target.focus({preventScroll: true})
      target.scrollIntoView({block: 'start'})
    }
    nav.append(button)
  }
}

// Manter o próprio formulário na aba preserva a foto e a chave de reenvio.
const dogDrafts = new Map()

function newDog(group, confirmation) {
  main.querySelectorAll('.add-dog')[snapshot.familias.indexOf(group)].focus()
  const dialog = panel('Cadastrar cão · ' + group.nome)
  const draft = dogDrafts.get(group.id)
  const form = draft?.form || clone('newDog').firstElementChild
  if (!draft) {
    form.elements.familia.value = group.id
    form.elements.chave.value = key()
  } else {
    dogDrafts.delete(group.id)
    clearError(form)
    form.querySelector('button').disabled = false
  }
  form.elements.nascimento.max = group.hoje
  if (confirmation) dialog.append(notice('success', confirmation))
  dialog.append(form)
}

async function openDog(group) {
  const draft = dogDrafts.get(group.id)
  if (!draft) return newDog(group)
  // Outra aba pode ter trocado de conta desde o último evento.
  await perform(readUpdates)
  if (disconnected || !navigator.onLine || dogDrafts.get(group.id) !== draft) return
  const current = snapshot?.familias.find(g => g.id === group.id)
  if (current) newDog(current)
}

function family(group) {
  const view = clone('group')
  schedule(view, group)
  expenses(view, group)
  view.querySelector('h2 span').textContent = group.nome
  view.querySelector('.name').textContent = group.nome
  view.querySelector('.name + small').textContent = group.fuso
  const members = view.querySelector('ul')
  for (const name of group.responsaveis) members.append(element('li', name))
  const dogs = view.querySelector('.dogs')
  if (!group.caes.length) {
    dogs.append(element('p', 'Ainda não há cães nesta família. Cadastre o primeiro para acompanhar o peso.'))
  }
  const batch = view.querySelector('.batch')
  batch.hidden = group.caes.length < 2
  batch.onclick = () => activityPanel(group)
  for (const dog of group.caes) dogs.append(dogCard(dog, group))
  if (!group.administrador) view.querySelector('form[action="/convidar"]').remove()
  for (const input of view.querySelectorAll('[name=familia]')) input.value = group.id
  view.querySelector('.add-dog').onclick = () => openDog(group)
  navigation(view, group)
  const box = view.querySelector('.export')
  box.querySelector('button').onclick = async () => {
    await perform(() => download(group, box))
    box.querySelector('button').focus()
  }
  return view
}

function showLink(token) {
  stopSync()
  const view = clone('link')
  const success = notice('success', 'Convite criado.')
  view.querySelector('section').prepend(success,
    notice('warning', 'Compartilhe em privado. O link vale por 24 horas e só pode ser usado uma vez.'))
  const field = view.querySelector('input')
  field.value = location.origin + '/#' + token
  field.addEventListener('click', () => field.select())
  main.replaceChildren(view)
  success.focus()
}

function preview(name, token) {
  stopSync()
  const view = clone('preview')
  const form = view.querySelector('form')
  view.querySelector('h2').textContent = 'Entrar em ' + name + '?'
  form.before(notice('warning', 'Seu nome ficará visível para os outros responsáveis.'))
  form.elements.convite.value = token
  main.replaceChildren(view)
  form.querySelector('button').focus()
}

async function api(path, data) {
  const options = {headers: {Accept: 'application/json'}, signal: AbortSignal.timeout(30000)}
  if (data) {
    if (disconnected || !navigator.onLine) throw new Error('Reconecte para enviar.')
    options.method = 'POST'
    if (data instanceof FormData) {
      options.body = data
    } else {
      options.headers['Content-Type'] = 'application/json'
      options.body = JSON.stringify(data)
    }
  }
  let response, result
  try {
    response = await fetch(path, options)
    result = await response.json()
  } catch (error) {
    if (error.name === 'TimeoutError') {
      throw new Error(data
        ? 'O envio não foi confirmado em 30 segundos. Confira o resultado antes de repetir.'
        : 'A consulta demorou mais de 30 segundos. Tente novamente.')
    }
    if (path === '/cadastro') {
      throw new Error('Não foi possível confirmar o cadastro. Confira a conexão e tente entrar antes de criar a conta de novo.')
    }
    throw new Error(data
      ? 'Não foi possível confirmar o envio. Confira a conexão e o registro antes de tentar novamente.'
      : 'Não foi possível carregar os dados. Confira a conexão e tente novamente.')
  }
  if (!response.ok) {
    const error = new Error(result.message)
    error.status = response.status
    error.code = result.code
    error.field = result.field
    error.recentes = result.recentes
    error.atual = result.atual
    error.reserva = result.reserva
    throw error
  }
  return result
}

async function home(confirmation, dogFamily) {
  try {
    const state = await api('/hoje')
    connection(false)
    if (!state.autenticado) return account()
    logout.hidden = false
    const token = sessionStorage.getItem('convite')
    if (token) {
      const {nome} = await api('/conferir', {convite: token})
      return preview(nome, token)
    }
    renderHome(state)
    sync()
    if (history.state?.settings) return showSettings(true)
    if (dogFamily) {
      const group = state.familias.find(g => g.id === dogFamily)
      if (group) return newDog(group, confirmation)
    }
    if (confirmation) {
      const success = notice('success', confirmation)
      main.prepend(success)
      success.focus()
    }
    window.scrollTo(0, 0)
  } catch (error) {
    if (error.status === 401) return account(notice('error', error.message))
    stopSync()
    const unavailable = error.status === 404
    if (unavailable) sessionStorage.removeItem('convite')
    const alert = notice('error', error.message)
    const retry = element('button', unavailable ? 'Voltar às famílias' : 'Tentar novamente')
    retry.dataset.home = ''
    main.replaceChildren(alert, retry)
    if (confirmation) main.prepend(notice('success', confirmation))
    if (!error.status || error.status >= 500) connection(true)
    alert.focus()
  }
}

function agendaConflict(error) {
  if (error.reserva) {
    const dose = error.reserva
    return 'A série continua ativa. ' + dose.assumida_por + ' assumiu a dose de ' +
      dateTime(dose.prevista) + ' no fuso da família. Só essa pessoa pode confirmar ou liberar em Revisar dose. Resolva todas as reservas e confirme o encerramento novamente.'
  }
  const item = error.atual
  if (!item) return error.message
  if (item.encerrada_em && !item.conclusao && !item.assumida_por) {
    return 'Série encerrada. Atualize Hoje antes de registrar este atraso.'
  }
  const detail = item.dose ? doseState(item) : item.conclusao
    ? 'Conclusão registrada por ' + item.autor + ' em ' + dateTime(item.conclusao)
    : item.adiado ? 'Aviso adiado para ' + dateTime(item.aviso)
    : 'O horário do aviso é ' + dateTime(item.aviso)
  return detail + '. Confira a agenda atualizada.'
}

async function submit(form, submitter) {
  beginAttempt(form)
  const path = form.getAttribute('action')
  const data = new FormData(form)
  if (form.dataset.zone) data.set('fuso_anterior', form.dataset.zone)
  if (path === '/familias/fuso') {
    form.closest('fieldset').querySelector('.notice')?.remove()
    data.set('fuso', data.get('fuso').trim())
    if (data.get('fuso') === data.get('fuso_anterior')) {
      return showError(form, 'A família já usa esse fuso. Escolha um fuso diferente.', 'fuso')
    }
  }
  const photo = form.elements.foto?.files[0]
  if (photo?.size > 5 * 1024 * 1024) {
    return showError(form, 'Escolha uma foto de até 5 MiB.', 'foto')
  }
  if (!photo) data.delete('foto')
  if (form.elements.senha) form.elements.senha.value = ''
  const button = submitter || form.querySelector('button')
  const label = button.textContent
  button.textContent = 'Enviando…'
  let result
  try {
    const body = photo ? data : Object.fromEntries(data)
    if (path === '/despesas') {
      body.valor = body.valor.trim()
      body.caes = data.getAll('caes')
    }
    for (const name of ['horas', 'antecedencia', 'versao']) {
      if (Object.hasOwn(body, name)) body[name] = Number(body[name])
    }
    result = await api(path, body)
  } catch (error) {
    if (error.code === 'fuso_alterado') {
      if (path === '/familias/fuso') return zoneResult(data, false)
      pending = true
      return showError(form, 'O fuso da família mudou. Nada foi salvo. Feche esta janela e confira os horários em Hoje antes de preencher novamente.')
    }
    if (error.atual || error.code === 'serie_encerrada' || error.reserva) {
      pending = true
      const warning = notice('warning', agendaConflict(error))
      const reload = element('button', 'Atualizar Hoje')
      reload.type = 'button'
      reload.dataset.home = ''
      if (path === '/tarefas/encerrar') form.closest('dialog').querySelector('header button').textContent = 'Fechar'
      if (path === '/doses') {
        const dialog = form.closest('dialog')
        dialog.replaceChildren(dialog.querySelector('header'), warning, reload)
      } else form.replaceChildren(warning, reload)
      return warning.focus()
    }
    if (error.status === 401 && path !== '/entrar') return account(notice('error', error.message))
    return showError(form, error.message, error.field)
  } finally {
    button.textContent = label
  }
  switch (path) {
    case '/cadastro':
      return home('Conta criada.')
    case '/convidar':
      return showLink(result.convite)
    case '/sair':
      sessionStorage.removeItem('convite')
      return account()
    case '/entrar':
      return home()
    case '/aceitar':
      sessionStorage.removeItem('convite')
      return home('Convite aceito.', button.hasAttribute('data-register-dog') && result.familia)
    case '/familias/fuso':
      return zoneResult(data, true)
    case '/familias':
      return home('Família criada.', button.hasAttribute('data-register-dog') && result.familia)
    case '/caes':
      return home('Cão cadastrado.')
    case '/despesas':
      return home('Despesa registrada em ' + monthName(data.get('data').slice(0, 7)) + '.')
    case '/tratamentos':
      return home('Tratamento cadastrado.')
    case '/doses':
      if (data.get('acao') === 'assumir') return home('Confira na agenda se a dose está com você. Após administrar, abra Revisar dose para confirmar.')
      return home(data.get('acao') === 'liberar' ? 'Liberação registrada. Confira a situação atual na agenda.' : 'Administração registrada.')
    case '/tarefas/encerrar':
      return home('Série encerrada. O histórico foi mantido.')
    case '/tarefas':
      return home('Tarefa criada.')
    case '/ocorrencias':
      return home(data.get('acao') === 'adiar' ? 'Aviso adiado.' : 'Conclusão registrada.')
    case '/pesagens':
      return home('Pesagem registrada.')
  }
}

// Apenas uma ação por vez pode substituir a tela ou consumir uma chave.
async function perform(action) {
  if (main.hasAttribute('aria-busy')) return
  generation++
  main.setAttribute('aria-busy', 'true')
  const buttons = document.querySelectorAll('button')
  for (const button of buttons) button.disabled = true
  try {
    await action()
  } finally {
    for (const button of buttons) button.disabled = false
    main.removeAttribute('aria-busy')
    if (disconnected || !navigator.onLine) connection(true)
  }
}

document.addEventListener('submit', event => {
  event.preventDefault()
  perform(() => submit(event.target, event.submitter))
})
document.addEventListener('click', event => {
  if (!event.target.closest('[data-home]')) return
  event.preventDefault()
  if (!settings.hidden) return history.back()
  perform(() => {
    if (main.querySelector('form[action="/aceitar"]')) sessionStorage.removeItem('convite')
    return home()
  })
})

function start() {
  if (location.hash) {
    sessionStorage.setItem('convite', location.hash.slice(1))
    history.replaceState(null, '', '/')
  }
  perform(() => home())
}

const connectionStatus = document.querySelector('#connection')
const preferences = document.querySelector('#preferences')
const settings = document.querySelector('#settings')
const zones = document.querySelector('#zones')
const statusText = document.querySelector('#pushStatus')
const pushButton = document.querySelector('#push')
const install = document.querySelector('#install')
let snapshot, stream, pending, disconnected = false
let generation = 0
let reconnectTimer

// O fragmento da URL é reservado aos convites. Manter Hoje montado preserva os formulários.
function showSettings(open) {
  main.hidden = open
  settings.hidden = !open
  preferences.hidden = open || !snapshot
  document.title = open ? 'Configurações · DiÁUrio' : 'Hoje · DiÁUrio'
  if (open) {
    const options = zones.querySelector('datalist')
    if (!options.children.length) {
      const names = Intl.supportedValuesOf?.('timeZone') || ['America/Sao_Paulo', 'America/Manaus', 'America/Rio_Branco', 'America/Noronha']
      options.append(...names.map(name => new Option(name, name)))
    }
    showInstallation()
    loadPush()
    settings.querySelector('h2').focus()
  } else {
    pushRequest++
    pushButton.onclick = null
    if (snapshot) preferences.focus()
  }
  window.scrollTo(0, 0)
}

preferences.onclick = () => {
  history.pushState({settings: true}, '')
  showSettings(true)
}
settings.querySelector('#back').onclick = () => history.back()
window.addEventListener('popstate', () => {
  if (snapshot && !location.hash) showSettings(!!history.state?.settings)
})

// Atualizações da agenda não devem interromper a edição de outro fuso.
function renderZones(state) {
  const list = zones.querySelector('div')
  zones.hidden = !state.familias.length
  if (snapshot?.usuario !== state.usuario) list.replaceChildren()
  for (const box of [...list.children]) {
    if (!state.familias.some(g => g.id === box.dataset.group)) box.remove()
  }
  for (const group of state.familias) {
    const previous = list.querySelector('[data-group="' + group.id + '"]')
    if (previous?.dataset.zone === group.fuso && !!previous.querySelector('form') === group.administrador) continue
    const box = clone('zone').firstElementChild
    box.dataset.group = group.id
    box.dataset.zone = group.fuso
    box.querySelector('legend').textContent = 'Família · ' + group.nome
    box.querySelector('p').textContent = 'Fuso atual · ' + group.fuso
    const form = box.querySelector('form')
    if (group.administrador) {
      form.elements.familia.value = group.id
      form.elements.fuso_anterior.value = group.fuso
      form.elements.chave.value = key()
      form.querySelector('button').disabled = disconnected
    } else {
      form.replaceWith(element('small', 'Só administradores podem alterar o fuso.'))
    }
    if (previous) previous.replaceWith(box)
    else list.append(box)
  }
}

async function zoneResult(data, saved) {
  // Ler o estado atual também após um reenvio, que pode confirmar uma troca antiga.
  await readUpdates()
  const box = zones.querySelector('[data-group="' + data.get('familia') + '"]')
  if (!box) return
  const form = box.querySelector('form')
  if (saved && form) {
    form.elements.fuso.value = ''
    form.elements.chave.value = key()
  }
  const message = saved
    ? notice('success', 'Troca de fuso registrada.')
    : notice('warning', 'O fuso da família mudou. Confira o fuso atual antes de tentar novamente.')
  box.querySelector('p').after(message)
  message.focus()
}

function firstDog(form) {
  const first = clone('firstDog')
  const start = first.querySelector('button')
  start.onclick = () => {
    const create = form.querySelector('button')
    create.dataset.registerDog = ''
    create.textContent = 'Criar família e cadastrar cão'
    start.replaceWith(element('p', 'Para entrar em uma família, abra o link do convite e escolha “Aceitar e cadastrar cão”.'))
    form.elements.nome.focus()
  }
  return first
}

function renderHome(state) {
  for (const [id, draft] of dogDrafts) {
    if (draft.user !== state.usuario || !state.familias.some(group => group.id === id)) dogDrafts.delete(id)
  }
  renderZones(state)
  snapshot = state
  pending = false
  const create = clone('family')
  main.replaceChildren()
  if (!state.familias.length) main.append(firstDog(create.querySelector('form')))
  const families = element('nav', '')
  families.setAttribute('aria-label', 'Ir para a família')
  families.className = 'actions'
  if (state.familias.length > 1) main.append(families)
  for (const group of state.familias) {
    const view = family(group)
    if (state.familias.length > 1) {
      const heading = view.querySelector('h2')
      const button = element('button', group.nome)
      button.className = 'secondary'
      button.onclick = () => {
        heading.focus({preventScroll: true})
        heading.scrollIntoView({block: 'start'})
      }
      families.append(button)
    }
    main.append(view)
  }
  main.append(create)
  connectionStatus.replaceChildren()
}

function connection(lost) {
  disconnected = lost
  clearTimeout(reconnectTimer)
  // Uma aba aberta offline pode não receber o evento online.
  if (lost) reconnectTimer = setTimeout(refresh, 4000)
  const dialog = main.querySelector('dialog[open]')
  for (const place of [connectionStatus, dialog]) {
    if (!place) continue
    place.querySelector('.offline')?.remove()
    if (lost) {
      const warning = notice('warning', navigator.onLine
        ? 'Não foi possível atualizar os dados. Aguarde a próxima tentativa automática ou toque em DiÁUrio.'
        : 'Sem conexão. Os dados podem estar desatualizados. Reconecte para registrar.')
      warning.classList.add('offline')
      place.prepend(warning)
    }
  }
  for (const button of document.querySelectorAll('#content button:not([data-home], dialog header button, .confirm-close button), form[action="/sair"] button, #zones button, #push')) {
    button.disabled = lost
  }
}

function stopSync() {
  generation++
  stream?.close()
  stream = snapshot = null
  zones.querySelector('div').replaceChildren()
  pending = false
  if (history.state?.settings) history.replaceState(null, '')
  showSettings(false)
  connectionStatus.replaceChildren()
}

function sync() {
  preferences.hidden = !settings.hidden
  if (!stream && 'EventSource' in window) {
    stream = new EventSource('/eventos')
    stream.onmessage = refresh
    stream.onerror = () => {
      if (stream?.readyState === EventSource.CLOSED) stream = null
      refresh()
    }
  }
}

// Uma consulta iniciada antes de uma ação local nunca substitui seu resultado.
async function refresh() {
  if (main.hasAttribute('aria-busy') || document.hidden || !navigator.onLine) {
    if (disconnected) {
      clearTimeout(reconnectTimer)
      reconnectTimer = setTimeout(refresh, 4000)
    }
    return
  }
  if (!snapshot) {
    if (disconnected) await perform(() => home())
    return
  }
  return readUpdates()
}

async function readUpdates() {
  const current = ++generation
  try {
    const state = await api('/hoje')
    if (generation !== current || !navigator.onLine) return
    const reconnected = disconnected
    if (reconnected) connection(false)
    if (!state.autenticado) return account(notice('error', 'Entre novamente.'))
    if (reconnected && !settings.hidden) loadPush()
    if (!pending && JSON.stringify(snapshot) === JSON.stringify(state)) return
    const sameAccess = state.usuario === snapshot.usuario &&
      snapshot.familias.every(group => state.familias.some(g => g.id === group.id))
    const dialog = main.querySelector('dialog[open]')
    if (sameAccess && (dialog || main.querySelector('details[open] form, form:focus-within, form[data-draft]'))) {
      renderZones(state)
      pending = true
      const place = dialog || connectionStatus
      if (!place.querySelector('.changed')) {
        const message = notice('info', dialog
          ? 'Hoje mudou. Feche esta janela para conferir a atualização.'
          : 'Hoje mudou. Termine o preenchimento ou toque em DiÁUrio para atualizar e descartar alterações.')
        message.classList.add('changed')
        place.prepend(message)
      }
      return
    }
    renderHome(state)
    if (!sameAccess) {
      if (!settings.hidden) loadPush()
      stream?.close()
      stream = null
      sync()
    }
  } catch (error) {
    if (current !== generation) return
    if (error.status === 401) return account(notice('error', error.message))
    connection(true)
  }
}

document.addEventListener('input', ({target}) => {
  if (target.form?.matches('[action="/familias"]')) target.form.dataset.draft = ''
})
main.addEventListener('toggle', event => {
  if (pending && !event.target.open) refresh()
}, true)
window.addEventListener('offline', () => connection(true))
window.addEventListener('online', refresh)
document.addEventListener('visibilitychange', refresh)
window.addEventListener('pageshow', event => { if (event.persisted) refresh() })
setInterval(() => {
  if (snapshot && !stream && !document.hidden && navigator.onLine) sync()
  refresh()
}, 30000)

const installStatus = document.querySelector('#installStatus')
let installPrompt
let installed = window.matchMedia('(display-mode: standalone)').matches || navigator.standalone === true

function showInstallation() {
  install.hidden = installed || !installPrompt
  installStatus.textContent = installed
    ? 'DiÁUrio instalado neste aparelho.'
    : installPrompt ? 'Instalação disponível neste navegador.'
    : 'Procure “Instalar aplicativo” no menu do navegador. No iPhone, use Compartilhar → Adicionar à Tela de Início.'
}

window.addEventListener('beforeinstallprompt', event => {
  event.preventDefault()
  installPrompt = event
  showInstallation()
})
install.onclick = async () => {
  const prompt = installPrompt
  installPrompt = null
  showInstallation()
  try {
    await prompt.prompt()
    const {outcome} = await prompt.userChoice
    if (!installed && outcome === 'accepted') installStatus.textContent = 'Instalação solicitada. Aguarde a confirmação do aparelho.'
  } catch {
    if (!installed) installStatus.textContent = 'Não foi possível abrir a instalação. Tente pelo menu do navegador.'
  }
}
window.addEventListener('appinstalled', () => {
  installed = true
  installPrompt = null
  showInstallation()
})
if ('serviceWorker' in navigator) {
  navigator.serviceWorker.register('/sw.js').catch(() => {})
  navigator.serviceWorker.addEventListener('message', refresh)
}

// O estado pode ser consultado sem abrir a página nem pedir permissão.
async function pushState() {
  if (!('serviceWorker' in navigator && 'PushManager' in window && 'Notification' in window)) {
    return {status: 'unsupported'}
  }
  if (Notification.permission === 'denied') return {status: 'blocked'}
  const config = await api('/avisos')
  if (!config.chave) return {status: 'unavailable'}
  const registration = await navigator.serviceWorker.getRegistration()
  if (!registration?.active) return {status: 'starting'}
  const manager = registration.pushManager
  const subscription = await manager.getSubscription()
  const active = config.ativo && subscription && Notification.permission === 'granted'
  return {status: active ? 'active' : 'inactive', manager, subscription, key: config.chave}
}

const pushMessages = {
  unsupported: 'Avisos indisponíveis neste navegador. No iPhone, abra pela Tela de Início.',
  blocked: 'Avisos bloqueados. Permita notificações para este site nas configurações do navegador.',
  unavailable: 'O servidor ainda não está configurado para enviar avisos.',
  starting: 'O serviço de avisos deste navegador ainda não está ativo. Reabra o aplicativo e tente novamente.',
  active: 'Avisos ativos neste aparelho até sair ou a sessão expirar.',
  inactive: 'Avisos desativados neste aparelho.'
}

let pushRequest = 0

async function loadPush() {
  const current = ++pushRequest
  pushButton.hidden = true
  pushButton.onclick = null
  statusText.textContent = 'Consultando avisos…'
  try {
    const state = await pushState()
    if (current !== pushRequest) return
    statusText.textContent = pushMessages[state.status]
    if (state.status !== 'active' && state.status !== 'inactive') return
    pushButton.hidden = false
    pushButton.textContent = state.status === 'active' ? 'Desativar avisos' : 'Ativar avisos'
    pushButton.onclick = () => perform(() => togglePush(state))
  } catch (error) {
    if (current !== pushRequest) return
    if (error.status === 401) return account(notice('error', error.message))
    statusText.textContent = error.status ? error.message : 'Não foi possível consultar os avisos. Tente novamente.'
  }
}

async function togglePush(state) {
  try {
    if (state.status === 'active') {
      await api('/avisos/desativar', {})
      await state.subscription.unsubscribe()
    } else {
      const permission = await Notification.requestPermission()
      if (permission !== 'granted') {
        statusText.textContent = permission === 'denied' ? pushMessages.blocked : 'Avisos não autorizados. As pendências continuam em Hoje.'
        pushButton.hidden = permission === 'denied'
        return
      }
      const key = Uint8Array.from(atob(state.key.replaceAll('-', '+').replaceAll('_', '/')), c => c.charCodeAt(0))
      const subscription = state.subscription || await state.manager.subscribe({userVisibleOnly: true, applicationServerKey: key})
      const {endpoint, keys} = subscription.toJSON()
      await api('/avisos', {endpoint, keys})
    }
    if (!settings.hidden) await loadPush()
  } catch (error) {
    if (error.status === 401) return account(notice('error', error.message))
    statusText.textContent = error.status ? error.message
      : 'Não foi possível confirmar a alteração. Confira a conexão e as permissões do navegador e tente novamente.'
  }
}

document.addEventListener('visibilitychange', () => {
  if (!document.hidden && !settings.hidden && !main.hasAttribute('aria-busy')) loadPush()
})
window.addEventListener('hashchange', start)
start()
