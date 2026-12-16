const main = document.querySelector('main')
const logout = document.querySelector('header form')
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

function clearError(form) {
  const field = form.querySelector('[aria-invalid]')
  field?.removeAttribute('aria-invalid')
  field?.removeAttribute('aria-describedby')
  form.querySelector('.error')?.remove()
}

function showError(form, message, name) {
  const previous = document.querySelector('[aria-invalid]')
  if (previous) clearError(previous.form)
  clearError(form)
  const alert = notice('error', message)
  const field = name && form.elements.namedItem(name)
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
  let message = 'Preencha este campo.'
  if (field.validity.typeMismatch) message = 'Informe um e-mail válido.'
  if (field.validity.rangeOverflow || field.validity.badInput) message = 'Informe uma data válida até hoje.'
  showError(field.form, message, field.name)
}, true)

function account(message, email = '') {
  logout.hidden = true
  main.replaceChildren(clone('account'))
  if (sessionStorage.getItem('convite')) {
    main.prepend(notice('info', 'Entre ou crie sua conta para conferir o convite.'))
  }
  const login = main.querySelector('form')
  login.elements.email.value = email
  if (message) {
    login.before(message)
    message.focus()
  }
}

function key() {
  return crypto.randomUUID().replaceAll('-', '')
}

function dogCard(dog, today) {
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

function family(group) {
  const view = clone('group')
  view.querySelector('h2 span').textContent = group.nome
  view.querySelector('.name').textContent = group.nome
  view.querySelector('small').textContent = group.fuso
  const members = view.querySelector('ul')
  for (const name of group.responsaveis) members.append(element('li', name))
  const dogs = view.querySelector('.dogs')
  if (!group.caes.length) {
    dogs.append(element('p', 'Ainda não há cães nesta família. Cadastre o primeiro para acompanhar o peso.'))
  }
  for (const dog of group.caes) dogs.append(dogCard(dog, group.hoje))
  if (!group.administrador) view.querySelector('form[action="/convidar"]').remove()
  for (const input of view.querySelectorAll('[name=familia]')) input.value = group.id
  const fields = view.querySelector('form[action="/caes"]').elements
  fields.chave.value = key()
  fields.nascimento.max = group.hoje
  return view
}

function showLink(token) {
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
  } catch {
    throw new Error(data
      ? 'Não foi possível confirmar o envio. Confira a conexão e o registro antes de tentar novamente.'
      : 'Não foi possível carregar os dados. Confira a conexão e tente novamente.')
  }
  if (!response.ok) {
    const error = new Error(result.message)
    error.status = response.status
    error.field = result.field
    throw error
  }
  return result
}

async function home(confirmation) {
  try {
    const state = await api('/hoje')
    if (!state.autenticado) return account()
    logout.hidden = false
    const token = sessionStorage.getItem('convite')
    if (token) {
      const {nome} = await api('/conferir', {convite: token})
      sessionStorage.removeItem('convite')
      return preview(nome, token)
    }
    main.replaceChildren(...state.familias.map(family), clone('family'))
    if (!state.familias.length) {
      main.prepend(element('p', 'Você ainda não participa de uma família.'))
    }
    if (confirmation) {
      const success = notice('success', confirmation)
      main.prepend(success)
      success.focus()
    }
    window.scrollTo(0, 0)
  } catch (error) {
    if (error.status === 401) return account(notice('error', error.message))
    const unavailable = error.status === 404
    if (unavailable) sessionStorage.removeItem('convite')
    const alert = notice('error', error.message)
    const retry = element('button', unavailable ? 'Voltar às famílias' : 'Tentar novamente')
    retry.dataset.home = ''
    main.replaceChildren(alert, retry)
    if (confirmation) main.prepend(notice('success', confirmation))
    alert.focus()
  }
}

async function submit(form) {
  clearError(form)
  const path = form.getAttribute('action')
  const data = new FormData(form)
  const photo = form.elements.foto?.files[0]
  if (photo?.size > 5 * 1024 * 1024) {
    return showError(form, 'Escolha uma foto de até 5 MiB.', 'foto')
  }
  if (!photo) data.delete('foto')
  if (form.elements.senha) form.elements.senha.value = ''
  const button = form.querySelector('button')
  const label = button.textContent
  button.textContent = 'Enviando…'
  let result
  try {
    result = await api(path, photo ? data : Object.fromEntries(data))
  } catch (error) {
    if (error.status === 401 && path !== '/entrar') return account(notice('error', error.message))
    return showError(form, error.message, error.field)
  } finally {
    button.textContent = label
  }
  switch (path) {
    case '/cadastro':
      return account(notice('success', 'Conta criada. Entre com seu e-mail e senha.'), data.get('email'))
    case '/convidar':
      return showLink(result.convite)
    case '/sair':
      sessionStorage.removeItem('convite')
      return account()
    case '/entrar':
      return home()
    case '/aceitar':
      return home('Convite aceito.')
    case '/familias':
      return home('Família criada.')
    case '/caes':
      return home('Cão cadastrado.')
    case '/pesagens':
      return home('Pesagem registrada.')
  }
}

// Apenas uma ação por vez pode substituir a tela ou consumir uma chave.
async function perform(action) {
  if (main.hasAttribute('aria-busy')) return
  main.setAttribute('aria-busy', 'true')
  const buttons = document.querySelectorAll('button')
  for (const button of buttons) button.disabled = true
  try {
    await action()
  } finally {
    for (const button of buttons) button.disabled = false
    main.removeAttribute('aria-busy')
  }
}

document.addEventListener('submit', event => {
  event.preventDefault()
  perform(() => submit(event.target))
})
document.addEventListener('click', event => {
  if (!event.target.closest('[data-home]')) return
  event.preventDefault()
  perform(() => home())
})

function start() {
  if (location.hash) {
    sessionStorage.setItem('convite', location.hash.slice(1))
    history.replaceState(null, '', '/')
  }
  perform(() => home())
}
window.addEventListener('hashchange', start)
start()
