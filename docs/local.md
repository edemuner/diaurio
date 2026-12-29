# Executar o DiÁUrio localmente

Use Docker com Compose v2, shell POSIX, OpenSSL e curl. Execute na raiz do projeto. A primeira compilação requer internet. O Go 1.25 e o PostgreSQL 17 rodam em contêineres.

## Primeira execução

Gere uma senha hexadecimal uma única vez. O Compose lê o arquivo ao lado de compose.yaml. Guarde a senha enquanto usar o volume. Alterar o arquivo depois da inicialização não altera a senha do banco.

```sh
(umask 077 && test ! -e deploy/.env && echo "POSTGRES_PASSWORD=$(openssl rand -hex 24)" > deploy/.env)
export COMPOSE_FILE=deploy/compose.yaml:deploy/compose.override.yaml
docker compose up --build --wait
curl -i http://127.0.0.1:8080/healthz
docker compose logs app
```

Em outro terminal, repita o `export`. Para trocar a porta da aplicação, defina `PORT` em `deploy/.env` e ajuste a URL. Em desenvolvimento, o [arquivo adicional](../deploy/compose.override.yaml) publica o PostgreSQL somente em `127.0.0.1:15432`. Se o encaminhador temporário `diaurio-dbeaver` ainda estiver em execução, pare-o com `docker stop diaurio-dbeaver` antes de subir o ambiente.

A aplicação recebe DATABASE_URL do Compose. Antes de servir HTTP, a única instância aplica as migrações Goose incorporadas ao binário. A primeira cria o esquema app. Qualifique as tabelas futuras com esse esquema. Para aplicar novas migrações, repita o comando de subida com --build. Em caso de falha, consulte os logs de app e db e confira as versões aplicadas.

```sh
docker compose exec db psql -U diaurio -c 'TABLE goose_db_version'
```

[GET /healthz](../api/openapi.yaml) retorna HTTP 200 com `{"status":"ok"}` ou 503 com `{"status":"unavailable"}` se a consulta ao banco falhar ou exceder dois segundos. Os logs da aplicação são JSON. A rota registra status e duração, sem parâmetros da URL. A página inicial está em [localhost](http://localhost:8080/).

Para parar e preservar os volumes dados e fotos, use `docker compose down`.

## PostgreSQL local pelo DBeaver

Crie uma conexão PostgreSQL com host `127.0.0.1`, porta `15432`, banco e usuário `diaurio`. Use a senha inicial de `POSTGRES_PASSWORD` em `deploy/.env`. Se já usava o encaminhador, reconecte a mesma conexão. Com a aplicação em execução, confira a porta com `docker compose port db 5432`. A saída esperada é `127.0.0.1:15432`.

No editor SQL do DBeaver, execute a consulta abaixo. Para conferir a persistência sem escritas simultâneas, rode `docker compose down` e `docker compose up --wait`, reconecte e compare o total. Confirme também que `curl -fsS http://127.0.0.1:8080/healthz` devolve `{"status":"ok"}`.

```sql
SELECT current_database(), current_user, count(*) AS total FROM app.caes;
```

Para executar sem publicar a porta do banco, inclusive no piloto, use apenas a [configuração base](../deploy/compose.yaml). Defina `export COMPOSE_FILE=deploy/compose.yaml` e rode `docker compose up --wait`. Evite a seleção automática de arquivos do Compose, que pode incluir o arquivo adicional.

## Verificação reproduzível

```sh
sh deploy/check.sh
```

O script usa um projeto temporário, senha aleatória e porta 18081 (ajustável por PORT). Valida banco vazio, reinício, indisponibilidade e recuperação. Executa os testes Go com detector de corridas e um banco de teste separado. Ao sair remove os contêineres e volumes desse projeto. É a mesma verificação configurada no GitHub Actions.

Para repetir apenas os testes no projeto local, use `docker compose run --build --rm test` e depois `docker compose --profile test down`. Fora do Compose, `go test -race ./...` pula a integração se TEST_DATABASE_URL estiver ausente. Aponte essa variável somente para um banco descartável.

## Atualizar para a etapa 3.3

Execute `docker compose up --build --wait` com COMPOSE_FILE definido como na primeira execução. O binário Go inclui a página inicial e o [cliente JavaScript](../internal/web/app.js). Não há migração de banco nem etapa de compilação separada do JavaScript. Reabra a página nas abas antigas após a atualização.

Os caminhos dos POST foram mantidos. Clientes que enviavam `application/x-www-form-urlencoded` e esperavam páginas HTML ou redirecionamentos precisam seguir o [contrato OpenAPI](../api/openapi.yaml). O servidor recusa esse tipo de conteúdo com HTTP 415. Envie um objeto JSON com campos de texto e `Content-Type: application/json`. Para sair, envie `{}`. Para cadastrar um cão com foto, envie os campos e o arquivo em `multipart/form-data`. A leitura privada da foto continua em JPEG.

A página consulta `GET /hoje` ao abrir, ao criar a conta, ao entrar e após alterações na família, nos cães ou nas pesagens. Sem sessão válida, a resposta é `{"autenticado":false,"familias":[]}`. Com sessão, cada família inclui os responsáveis, os cartões e o dia local em `hoje` (AAAA-MM-DD). O navegador usa essa data nos formulários. As datas exibidas no cartão vêm em DD/MM/AAAA. O link de convite guarda o código no fragmento após `#`. O cliente retira o fragmento da barra de endereço e usa o código no corpo dos POST de conferência e aceite.

Para conferir a troca de dados, abra a aba Rede e filtre por Fetch/XHR. Envie o cadastro com senha curta e depois corrija o campo. Confira os dois corpos de resposta e os IDs conforme [o roteiro de diagnóstico](#investigar-uma-requisição). A aba não deve carregar outro documento.

```json
{"code":"senha_curta","field":"senha","message":"Use uma senha de pelo menos 8 caracteres."}
```

```json
{"ok":true}
```

A API devolve `code` e `message` nos erros e inclui `field` quando há um campo a corrigir. Se a conexão falhar ou a resposta demorar mais de 30 segundos, o cliente avisa e não reenvia automaticamente. A gravação pode ter ocorrido. Para um perfil ou peso, repita os mesmos dados no formulário aberto para reutilizar a chave. Mudar os dados de uma chave já gravada retorna 409. Para outras ações, confira o resultado antes de repetir. Se a gravação foi confirmada e apenas a leitura de Hoje falhou, **Tentar novamente** repete a consulta.

## Contas e família

A migração 002 cria contas, sessões, famílias, membros e convites na subida. Para reproduzir em desenvolvimento, use dois perfis de navegador separados e a mesma origem `http://localhost:8080`. O navegador precisa aceitar cookies Secure em localhost. Fora do ambiente local, use HTTPS e preserve o Host no proxy. A interface requer JavaScript. Os POST exigem Origin da própria aplicação.

1. Cadastre Ana com um e-mail fictício e senha de 8 a 50 caracteres. O cadastro já inicia a sessão. Recarregue a página e confirme que a sessão continua ativa. Em **Nova família**, informe apenas Casa Verde. O servidor define o fuso inicial `America/Sao_Paulo`. Só o administrador ativo pode criar convites.
2. Clique em **Criar convite**. Copie o link inteiro e abra no segundo perfil. Em uso real, compartilhe por canal privado. Qualquer pessoa com o link e uma conta elegível pode entrar. O link expira em 24 horas.
3. Na mesma aba, cadastre João. Confira o nome Casa Verde na prévia. Recarregue e verifique que a entrada na família ainda depende da sua confirmação. Escolha **Aceitar convite**. Na aba de Ana, use **Voltar às famílias**. Ambos devem ver os dois nomes.
4. Em outro perfil, crie Bia e Casa Azul. Confira que Casa Verde não aparece e que o link usado falha. O teste TestFamilias também força a expiração no banco descartável e simula dois aceites simultâneos.

O servidor cria conta e sessão na mesma operação. Se o cadastro falhar, nenhum cookie novo é enviado. Se perder a resposta, tente entrar antes de repetir o cadastro. A sessão dura 30 dias. **Sair** revoga apenas a sessão atual. Cadastro e entrada compartilham um limite de 12 tentativas por minuto por IP no processo. Um proxy pode concentrar clientes no mesmo limite. Não há verificação de titularidade de e-mail.

### Fuso horário da família

A atualização do fuso exige apenas uma nova imagem da aplicação. Com `COMPOSE_FILE` definido e o banco local em execução, rode `docker compose up --build --wait --no-deps app`. Não há migração. Na [API](../api/openapi.yaml), envie `{"nome":"Casa Verde"}` em `POST /familias`. O servidor define `America/Sao_Paulo`. Se o cliente antigo informar outro valor, recebe 400.

Em **Hoje → Configurações → Fuso horário da família**, confira o nome e o fuso de cada família. Como Ana, procure ou digite `America/Manaus` em **Novo fuso horário** na Casa Verde e toque em **Salvar fuso**. João pode consultar o valor. Apenas administradores ativos da família veem o formulário de edição.

O dia e o mês dos gastos podem mudar para todos. As datas de nascimento, pesagem e despesa permanecem iguais. Confira o fuso original ao lado do último dia de uma série se ele diferir do atual. Por exemplo, a dose prevista para 00h30 de 01/01 em São Paulo aparece às 23h30 de 31/12 em Manaus. A troca preserva reservas e avisos adiados.

Se o fuso mudar durante o preenchimento de uma tarefa, tratamento ou adiamento, o servidor recusa a gravação. Confira os valores antes de fechar a janela, revise a agenda atualizada e abra o formulário novamente. A PWA envia o campo opcional `fuso_anterior` nessas três operações. Clientes anteriores que omitem o campo usam o fuso vigente ao gravar.

Para testar a troca diretamente na API, consulte `GET /hoje` na sessão de Ana. Use o identificador e o fuso da família escolhida. Confira se `administrador` é verdadeiro e envie o JSON abaixo em `POST /familias/fuso`, substituindo os valores de exemplo e gerando uma chave nova por edição.

```json
{"familia":"12345678-1234-4234-8234-123456789abc","chave":"0123456789abcdef0123456789abcdef","fuso_anterior":"America/Sao_Paulo","fuso":"America/Manaus"}
```

Confira o novo fuso em Hoje nas duas contas. Uma tarefa diária de 08h de São Paulo aparece às 07h em Manaus. O campo `fuso_original` indica como interpretar o último dia da série. Uma nova tarefa às 08h segue Manaus. Ao reenviar após perda de resposta, mantenha o corpo e a chave. Em 409, consulte Hoje antes de tentar outra edição. A conta de João, sem administração, recebe 404 ao tentar a troca.

### Recuperação administrativa

Confirme a identidade por canal privado antes de redefinir a senha. Use de 8 a 50 caracteres, contados por ponto de código Unicode, como no cadastro. Senhas antigas continuam válidas para entrar. Com o Compose em execução e COMPOSE_FILE definido, use Bash e substitua o endereço fictício. O comando lê uma linha pela entrada padrão e revoga todas as sessões da conta na mesma transação.

```bash
read -rs -p 'Nova senha: ' nova_senha
printf '\n'
printf '%s\n' "$nova_senha" | docker compose exec -T app diaurio redefinir-senha ana@example.org
unset nova_senha
```

### Teste no navegador

Com Node.js 24, Google Chrome e a aplicação em um ambiente descartável, execute na raiz do projeto. O [teste de acesso](../tests/e2e/acesso.cjs) alterna os formulários e confere foco, rede e e-mail duplicado. O [teste de família](../tests/e2e/familia.cjs) cria três contas fictícias em perfis separados e mantém os registros no banco escolhido. Para outra porta, ajuste BASE_URL. Ao executar toda a sequência, respeite o limite de 12 tentativas de cadastro ou entrada por minuto. A pausa abaixo separa os dois grupos de testes.

```sh
deps=$(mktemp -d)
npm install --prefix "$deps" --ignore-scripts playwright-core@1.66.0
NODE_PATH="$deps/node_modules" BASE_URL=http://localhost:8080 node tests/e2e/acesso.cjs
NODE_PATH="$deps/node_modules" BASE_URL=http://localhost:8080 node tests/e2e/configuracoes.cjs
NODE_PATH="$deps/node_modules" BASE_URL=http://localhost:8080 node tests/e2e/fuso.cjs
NODE_PATH="$deps/node_modules" BASE_URL=http://localhost:8080 node tests/e2e/caes.cjs
sleep 61
NODE_PATH="$deps/node_modules" BASE_URL=http://localhost:8080 node tests/e2e/familia.cjs
NODE_PATH="$deps/node_modules" BASE_URL=http://localhost:8080 node tests/e2e/encerramento.cjs
NODE_PATH="$deps/node_modules" BASE_URL=http://localhost:8080 node tests/e2e/instalacao.cjs
```

### Feedback dos formulários

No teste do navegador, Ana usa o tema claro e João usa o escuro. Para conferir manualmente, abra a página a 375 × 760, ative o leitor de tela e siga estes passos em cada tema.

1. Em **Primeiro acesso**, informe nome e e-mail fictícios e uma senha de sete letras. Pressione Tab e Enter para enviar.
2. Confira o foco na senha vazia, com borda de erro, e o aviso logo abaixo. O leitor deve anunciar o campo inválido e a orientação de pelo menos 8 caracteres. Nome e e-mail devem continuar preenchidos.
3. Digite uma senha válida. O aviso desaparece ao editar. Pressione Tab e Enter novamente e confira a abertura de Hoje sem repetir a senha.
4. Use **Sair** e tente entrar com a senha incorreta. O aviso recebe foco junto ao botão **Entrar**. O servidor não devolve a senha.
5. Em **Primeiro acesso**, repita o cadastro com o mesmo e-mail. O erro anterior desaparece e o novo aviso recebe foco no campo de e-mail. A resposta 409 traz `email_cadastrado` e orienta a entrar ou usar outro endereço, sem informar nome ou família. Teste a ordem inversa e um campo obrigatório vazio. Só o erro atual deve permanecer.
6. Confira que um convite indisponível orienta a conferir o link ou pedir outro. Nos conflitos 409 de registro, confira a refeição recente, a situação atual da ocorrência ou os dados já enviados com a mesma chave antes de repetir uma ação.

No perfil, escolha uma imagem inválida e confira se **Cadastrar cão** permanece aberto com os textos preenchidos. Substitua a foto inválida. Se outro campo precisar de correção, a imagem selecionada continua no formulário. Na pesagem, experimente um peso zero e depois uma data anterior ao nascimento. Confira se apenas o cartão correspondente abre para correção. O envio corrigido usa a mesma chave.

O navegador orienta sobre campos obrigatórios, formato de e-mail, datas e tamanho da foto. A validação no servidor continua valendo.

### Fechar uma janela em edição

Depois de alterar um formulário, toque em **Fechar** ou pressione Esc. Na confirmação, **Continuar editando** ou Esc devolve o foco à janela com os dados e os erros de validação preservados. **Descartar** fecha a janela e apaga o preenchimento local. Essa escolha não desfaz um envio que o servidor já recebeu. Se a resposta se perdeu, confira o registro antes de tentar novamente.

A confirmação também funciona sem conexão. A janela fecha direto se você voltar aos valores iniciais ou se o envio for bem-sucedido. Durante o envio, aguarde a resposta. Consultar o histórico ou mudar o mês em **Ver gastos** dispensa a confirmação.

## Cães e Hoje

Ao subir a nova imagem, a migração 003 cria os perfis e pesagens. O Compose monta o volume privado `fotos` em `/fotos`. Preserve esse volume junto com `dados` ao copiar ou restaurar a instalação. Pause as escritas durante a cópia e restaure os dois volumes do mesmo instante antes de iniciar a aplicação. O comando `docker compose down -v` apaga ambos.

### Cadastrar um cão

- **Primeiro acesso.** Em Hoje, toque em **Cadastrar cão**. Você pode criar uma família só para você. Informe o nome da família e escolha **Criar família e cadastrar cão**.
- **Por convite.** Abra o link, confira o nome da família e escolha **Aceitar e cadastrar cão**. Para entrar sem abrir o cadastro, use **Aceitar convite**.
- **Quem já participa.** Toque em **Cadastrar cão** antes da agenda. Qualquer membro ativo pode cadastrar. Se participar de mais de uma família, use o nome no topo de Hoje para ir diretamente ao grupo desejado.

Confira a família no título da janela. A [API](../api/openapi.yaml) devolve o identificador em `familia` com `ok: true` ao criar o grupo ou aceitar o convite. O aplicativo usa esse identificador para abrir o cadastro na família escolhida.

Para interromper o cadastro, use **Fechar** ou Esc e escolha **Guardar rascunho**. Registre o passeio e toque em **Cadastrar cão** na mesma família e na mesma aba. O aplicativo confere o acesso e recupera os campos e a foto. Se outra pessoa registrar um cuidado durante o preenchimento, guarde o rascunho para conferir a atualização e retome o cadastro da mesma forma.

Cada família pode ter um rascunho por aba. Salvar o cão, escolher **Descartar** ou perder o acesso à família apaga esse rascunho. Sair, perder a sessão, trocar de conta, recarregar ou fechar a aba apaga todos os rascunhos da aba. Se a resposta de um envio se perder, confira Hoje antes de repetir. O [teste no Chrome](../tests/e2e/caes.cjs) verifica o reenvio com os mesmos dados e a mesma chave.

Só o nome do cão é obrigatório. Fotos JPEG ou PNG de até 5 MiB e 16 megapixels são convertidas para JPEG sem metadados. Em **Ver perfil**, confira as informações compartilhadas. Em **Registrar peso**, informe kg com até três casas decimais e uma data entre o nascimento, se conhecido, e hoje no fuso da família. O cartão mostra a medição de data mais recente. Na mesma data prevalece a última inserção. No segundo aparelho, toque em **DiÁUrio** para consultar Hoje novamente.

O teste no navegador acima também cadastra três cães com imagens sintéticas, registra pesagens e verifica os cartões nos temas claro e escuro. Simula a perda da resposta após salvar uma pesagem e uma falha na consulta de Hoje. Confere o reenvio, a saída e a permanência no mesmo documento nos três contextos. A preferência acompanha o sistema.

## Etapa 4 • Rotina e histórico

Com COMPOSE_FILE definido, execute `docker compose up --build --wait` e reabra a página nas abas antigas. A [migração 004](../migrations/004_rotina.sql) cria operações e atividades no volume do banco. Preserve os volumes existentes. A nova versão do [contrato HTTP](../api/openapi.yaml) adiciona `ultimas` a cada cartão e aceita uma lista de cães em `POST /atividades`.

1. Na conta de Ana, em Hoje, escolha **Registrar para vários**. A opção aparece a partir do segundo cão. Confira a seleção, o último registro exibido e a porção de cada cão em gramas inteiras. Experimente 100 g para Mel, 120 g para Lua e 135 g para Bento. As notas opcionais valem para todo o lote. Toque em **Registrar agora**.
2. Na conta de João, toque em **DiÁUrio** para atualizar Hoje. Confira a hora, Ana e a porção nos três cartões. No cartão de Mel, toque em **Passeio** e **Registrar agora**. Para passear com vários cães, escolha **Registrar para vários**, mude **Atividade** para **Passeio** e desmarque quem ficou em casa.
3. Abra **Histórico** no cartão de Mel em qualquer conta. Cada abertura consulta o servidor. Os registros aparecem do mais recente ao mais antigo, em páginas de 20. Confira o passeio de João, a refeição de Ana e as notas. Hoje mostra o último registro de cada tipo, com a data quando for de outro dia. A hora é a do registro no servidor, exibida no fuso da família.
4. Tente registrar outra refeição para Mel em até 30 minutos. O aviso mostra quem registrou, quando e quantos gramas. O lote inteiro fica sem gravação. Para cancelar, toque em **Fechar** e depois em **Descartar**. Se for outra refeição, marque a confirmação e envie novamente. Uma refeição mais recente exige nova revisão. A janela atravessa a meia-noite. Passeios independentes não têm esse alerta.
5. Se a resposta se perder, confira o histórico no outro aparelho ou repita o envio sem alterar nem fechar o formulário. A mesma chave e os mesmos dados recuperam o resultado. Fechar o formulário e abrir outro cria uma nova chave. Não há fila offline.

O registro indica o que o responsável informou no sistema. Ele não comprova que o cuidado aconteceu. Hoje consulta as alterações do outro aparelho automaticamente.

## Etapa 5 • Agenda

Com COMPOSE_FILE definido, execute `docker compose up --build --wait` e recarregue as abas abertas. A [migração 005](../migrations/005_agenda.sql) cria tarefas e ocorrências e liga cada conclusão a uma atividade do histórico. Preserve os volumes. A reversão da migração remove a agenda e falha se houver conclusões. Para voltar à versão anterior com os dados de antes da atualização, restaure a cópia anterior do banco e das fotos em ambiente isolado.

1. Na conta de Ana, com três cães cadastrados, toque em **Nova tarefa** em Hoje. Informe **Escovar o pelo**, escolha Mel e atribua a João. Para demonstrar o atraso, escolha ontem às 07h45, repetição diária até amanhã e antecedência de 15 minutos. Confira a ocorrência atrasada e o aviso das 07h30. A seção **Próximos dias** mostra a próxima pendência já gerada após hoje de cada tarefa.
2. Toque em **Adiar aviso** na ocorrência de ontem. Escolha um horário futuro posterior ao aviso atual. O horário original, o atraso e as outras ocorrências permanecem iguais. O horário do aviso fica salvo. Veja a configuração de avisos na etapa 7.
3. Na conta de João, toque em **DiÁUrio** para atualizar Hoje. Abra **Concluir** nos dois aparelhos. Após realizar o cuidado, confirme em um e tente confirmar no outro. Apenas a primeira conclusão entra no histórico. O outro aparelho mostra quem registrou e oferece **Atualizar Hoje**. A atribuição orienta a divisão das tarefas. Qualquer membro ativo pode registrar com sua própria conta.
4. Confira **Concluídas hoje** e abra **Histórico** no cartão de Mel. Compare o horário previsto com o horário do registro e a autoria. Na virada do dia da família, as conclusões antigas continuam no histórico e as pendências anteriores seguem em Hoje. O registro não comprova a realização física do cuidado.
5. Em ambiente de teste, compare a consulta abaixo antes e depois de `docker compose restart app` e `docker compose up --wait`. As duas colunas devem coincidir. Uma tarefa diária de ontem até amanhã tem três ocorrências. Em tarefas abertas, o total pode aumentar com o avanço do tempo.

```sh
docker compose exec db psql -U diaurio -c 'SELECT count(*) AS total, count(DISTINCT (tarefa_id, prevista)) AS distintas FROM app.ocorrencias'
```

A agenda usa o fuso da família mesmo quando o celular está em outro fuso. **Uma vez** gera um único horário. **Diária** e **Semanal** mantêm a hora civil no fuso original da série. Em mudanças de horário de verão, o sistema rejeita um início inexistente, pula repetições em horários inexistentes e gera uma única ocorrência quando a hora se repete. **Por intervalo** conta de 1 a 8.760 horas decorridas. O último dia é inclusivo. Sem data final, a sequência continua. O início admite até 366 dias de retroatividade e a antecedência vai de zero a sete dias.

O servidor cria a primeira ocorrência mesmo se o início for distante. Gera as demais até oito dias à frente, repõe na inicialização e verifica a cada hora. Cada transação salva também o próximo instante a gerar. A unicidade por tarefa e horário protege o reprocessamento. Se a reposição falhar, consulte os logs de app e db. O [contrato HTTP](../api/openapi.yaml) descreve os campos de `GET /hoje`, `POST /tarefas` e `POST /ocorrencias`. Se a resposta se perder, repita o envio no mesmo formulário sem editar os dados.

### Encerramento de séries em C4

Faça uma [cópia coordenada do banco e das fotos](piloto.md) antes de atualizar. Com o Compose configurado, execute `docker compose up --build --wait`. Confira a versão 9 em `docker compose exec db psql -U diaurio -c 'TABLE goose_db_version'`. A [migração 009](../migrations/009_encerramento.sql) preserva todas as séries existentes. A reversão é bloqueada se já houver encerramentos. Para recuperar a versão anterior, restaure a cópia anterior em volumes separados com a imagem correspondente.

Para testar o [serviço interno](../internal/agenda/encerramento.go) com dados fictícios, use `sh deploy/check.sh`. O [teste de integração](../migrations/encerramento_test.go) exercita o corte e o reinício. Veja como [encerrar pelo aplicativo](#encerrar-uma-série-em-c7).

### Horários já gerados em C5

C5 usa a migração 009. No [contrato HTTP](../api/openapi.yaml), `GET /hoje` informa `encerrada_em` no fuso da família para as ocorrências de uma série encerrada. A agenda conserva as conclusões do dia e as pendências previstas antes do corte. Nessa série, `aviso` e `adiado` guardam o histórico do aviso. O servidor recusa novos adiamentos.

Se uma ação usar a versão anterior ao encerramento, atualize Hoje. Para um atraso mantido, use a versão atual para concluir a tarefa ou consulte novamente `GET /doses` e siga o fluxo de reserva. Uma pendência suspensa retorna 409 com `serie_encerrada` ao tentar revisá-la ou alterá-la. Se a resposta de uma gravação se perder, reenvie os mesmos dados com a mesma chave para recuperar o resultado original.

Execute `sh deploy/check.sh` para reproduzir o [teste de corte](../migrations/corte_test.go) com horários já gerados. Ele simula o encerramento pelo serviço interno e verifica as consultas, os conflitos e os reenvios nas rotas existentes.

### Lembretes de séries encerradas em C6

Com a migração 009 já aplicada, atualize a aplicação com `docker compose up --build --wait`. Ao encerrar uma série de tarefa ou tratamento, a [fila](../internal/avisos/fila.go) deixa de criar lembretes para todos os horários, inclusive atrasos com aviso adiado. Lembretes pendentes passam a `cancelado` na próxima tentativa. Um envio já em curso pode chegar após o encerramento. Confira Hoje antes de agir.

Para verificar sem enviar notificações reais, execute `sh deploy/check.sh`. O [teste de avisos](../migrations/avisos_test.go) simula uma falha temporária e encerra uma de duas séries iguais pelo serviço interno. Só o lembrete da outra série e o aviso da conclusão registrada devem sair após o corte.

### Encerrar uma série em C7

Com a [migração 009](#encerramento-de-séries-em-c4) já aplicada e o banco em execução, use `docker compose up --build --wait --no-deps app` e reabra a aplicação nas duas contas.

1. Em **Hoje → Agenda**, localize uma pendência da série. Se necessário, abra **Próximos dias**. Toque em **Encerrar série**. A opção aparece para quem criou a série e para administradores ativos da família. Vale para tarefas e tratamentos recorrentes, inclusive com data final.
2. Confira a família, o cão, o nome, a frequência e o horário selecionado. **Cancelar** ou Esc mantém a série. **Confirmar encerramento** suspende as pendências previstas a partir da confirmação no servidor. Todos os lembretes da série param, inclusive os adiados. Um envio em andamento pode chegar depois.
3. Se houver dose assumida, confira quem assumiu e o horário indicado. Toque em **Atualizar Hoje**. Em **Revisar dose**, apenas quem assumiu pode confirmar após a administração ou liberar se tiver certeza de que não administrou. Na dúvida, mantenha a reserva e confira com a família. Após resolver todas as reservas, abra **Encerrar série** e confirme novamente.
4. Verifique nos dois aparelhos que os atrasos permanecem identificados, sem **Adiar aviso**. Para registrar um cuidado anterior, use **Concluir** ou **Revisar dose**. Encerrar não registra um cuidado. Confira as conclusões e a autoria em **Histórico**.

Na [API](../api/openapi.yaml), leia `pode_encerrar` e `tarefa` em `GET /hoje`. Envie `familia`, `tarefa` e uma nova `chave` a `POST /tarefas/encerrar`. Se perder a resposta, repita os mesmos dados e chave. Em 409 com `dose_assumida`, consulte `reserva`. Em `serie_encerrada`, atualize Hoje. Falta de acesso, série inexistente e ocorrência única recebem 404.

O [teste no Chrome](../tests/e2e/encerramento.cjs) usa dois perfis e três cães fictícios. Para incluir o reinício, use as dependências do [teste no navegador](#teste-no-navegador) e um projeto Compose descartável em execução. Exporte `COMPOSE_FILE`, `COMPOSE_PROJECT_NAME` e `BASE_URL` desse mesmo projeto e execute `REINICIAR_APP=1 NODE_PATH="$deps/node_modules" node tests/e2e/encerramento.cjs`.

## Etapa 6 • Medicamentos

Preserve os volumes do banco e das fotos. Com COMPOSE_FILE definido, execute `docker compose up --build --wait` e reabra as abas antigas. A [migração 006](../migrations/006_medicamentos.sql) vincula os tratamentos à agenda e acrescenta a autoria da reserva e os dados da administração. O retorno à migração anterior é bloqueado se já houver tratamentos. Para recuperar o ambiente anterior, restaure a cópia coordenada do banco e das fotos em ambiente isolado e use a imagem correspondente.

### Demonstração com dados fictícios

1. Na conta de Ana, com Mel, Lua e Bento cadastrados, toque em **Medicamento** no cartão de Mel. Informe **Teste M**, dose **0,125**, unidade **mL** e início hoje às 00h05. Escolha repetição diária até amanhã. Confira os dois horários em Hoje e em **Próximos dias**. A agenda respeita o último dia inclusive e permite adiar só o aviso.
2. Na conta de João, toque em **DiÁUrio**. Nos dois aparelhos, abra **Revisar dose** no mesmo horário. Confira o cão, medicamento, dose, horário previsto e último registro do mesmo medicamento. A revisão procura o nome exato naquele cão, inclusive em tratamentos anteriores. Já o cartão mostra a última dose registrada de qualquer medicamento.
3. Toque em **Vou administrar** nos dois aparelhos. Confira qual conta assumiu a dose. O outro aparelho recebe o estado atual e oferece **Atualizar Hoje**. Feche e reabra a tela. A dose permanece assumida, sem registro de administração. O tempo e o reinício do servidor não a liberam.
4. Para simular desistência sem administração, na conta que assumiu, escolha **Revisar dose**, **Liberar a dose** e **Não administrei, liberar dose**. Outra conta pode então assumir. Se houver dúvida sobre o que ocorreu, mantenha a reserva e confira com a família.
5. Para simular a conclusão, use **Revisar dose**, preencha as notas se desejar e toque em **Confirmar administração**. Confirme apenas após realizar o cuidado. Confira uma única entrada em **Histórico**, com autoria, dose, unidade, horário previsto e instante do registro no servidor. A próxima dose permanece independente.

O [contrato](../api/openapi.yaml) descreve `POST /tratamentos`, `GET /doses?ocorrencia=…` e `POST /doses`. Cada ação usa sua própria chave. Se perder a resposta, confira o estado online antes de agir. Reenviar os mesmos dados no mesmo formulário recupera a operação original. Reabra a revisão para consultar a situação atual. Uma dose assumida só pode ser resolvida pela própria conta. Se for preciso recuperar a senha, use o procedimento administrativo deste guia.

A proteção contra registros duplicados vale para o mesmo horário de um tratamento. Ela não abrange cadastros separados nem comprova que o cuidado aconteceu.

## Investigar uma requisição

Com o app em execução, acompanhe os eventos JSON na raiz do projeto.

```sh
docker compose -f deploy/compose.yaml logs -f app
```

Em ambiente descartável, abra a aba Rede do navegador e cadastre uma conta fictícia com nome e e-mail válidos e uma senha de 7 caracteres. Confira a orientação na tela. Selecione o POST /cadastro com status 400 e copie o cabeçalho de resposta `X-Request-ID`. Para filtrar o histórico, substitua ID_COPIADO pelo valor recebido.

```sh
docker compose -f deploy/compose.yaml logs app | grep -F '"request_id":"ID_COPIADO"'
```

Confira `metodo`, `rota`, `status`, `duracao_ms`, `campo` igual a `senha` e `motivo` igual a `senha_curta`. Outros motivos possíveis no cadastro são `senha_longa`, `nome_invalido`, `email_invalido` e `email_cadastrado` (409). O servidor rejeita JSON com UTF-8 inválido antes de validar os campos. Repita com senha de 8 a 50 caracteres. A criação retorna 200 com outro ID e sem campo ou motivo.

A validação de campo também registra códigos para família, perfil, foto e pesagem, como `fuso_invalido` e `peso_invalido`. O servidor gera o ID a cada requisição. A rota usa o padrão registrado e fica vazia quando nenhuma rota foi selecionada. Os eventos de acesso omitem valores do formulário, parâmetros da URL, cookies e tokens.

## Configurações

Para atualizar a interface, rode `docker compose up --build --wait` com COMPOSE_FILE definido como na primeira execução. Feche todas as abas e janelas do aplicativo e reabra com conexão para atualizar os arquivos da PWA. A mudança de interface não exige migração de banco.

Em **Hoje**, toque em **Configurações** ao lado de **Sair**. O botão aparece mesmo antes de criar uma família. **Voltar para Hoje** e o comando de voltar do navegador retornam ao formulário em edição. Recarregar a página pode descartar o preenchimento.

- **[Fuso horário da família](#fuso-horário-da-família)** aparece para membros ativos. Cada família tem seu próprio ajuste.
- **Instalação** explica como adicionar o ícone à tela de início. Use **Instalar no aparelho** quando o navegador oferecer essa opção. Ao abrir pelo ícone em modo independente, confira a indicação de aplicativo instalado.
- **Notificações** informa se este aparelho pode receber avisos. A solicitação de permissão só ocorre após tocar em **Ativar avisos**. Se a permissão estiver bloqueada, libere as notificações do site no navegador. Sem VAPID, a tela informa a indisponibilidade do envio. Instalar não ativa os avisos.

O [teste de Configurações](../tests/e2e/configuracoes.cjs) cria uma conta sem família, verifica a navegação nos dois temas e simula a oferta de instalação, o serviço de notificações e a assinatura. A perda da sessão é verificada com a API local.

## Etapa 7 • Instalação e avisos

Com o arquivo Compose definido como na primeira execução, use `docker compose up --build --wait`. A [migração 007](../migrations/007_avisos.sql) acrescenta revisões, assinaturas e fila. Os horários já cadastrados continuam válidos. A reversão elimina a fila e as assinaturas. Faça uma cópia antes de atualizar. Em restaurações de teste, deixe VAPID desativado para evitar avisos reais.

**Sem push.** Deixe as duas variáveis VAPID vazias. O aplicativo continua instalável e a lista Hoje funciona com os avisos bloqueados ou indisponíveis. Use localhost no computador. Para os celulares, sirva a mesma origem por HTTPS com certificado confiável, preserve o cabeçalho Host e encaminhe `/eventos` sem acumular a resposta no proxy. Não publique a porta do PostgreSQL. O Compose local publica apenas a aplicação em loopback e não inclui o proxy.

**Com push.** Em uma instalação nova, gere a chave uma vez e guarde-a junto dos segredos do servidor. Substitua o endereço de exemplo por um contato do operador. Os comandos abaixo pressupõem que o arquivo privado da primeira execução existe. Não repita se já houver configuração VAPID.

```sh
test -f deploy/.env && ! grep -q '^VAPID_' deploy/.env && (
  umask 077
  printf 'VAPID_PRIVATE_KEY=%s\n' "$(openssl rand -base64 32 | tr '+/' '-_' | tr -d '=')"
  printf 'VAPID_EMAIL=%s\n' 'operador@example.org'
) >> deploy/.env
docker compose up --build --wait
```

A chave privada usa 32 bytes em base64url sem preenchimento. O servidor deriva a chave pública. Configuração parcial ou inválida impede a inicialização. O aplicativo aceita endpoints HTTPS de Google FCM, Mozilla, Apple e subdomínios de notify.windows.com. A saída do servidor precisa alcançar o provedor. Ao trocar a chave, remova a assinatura anterior no navegador e ative novamente. Proteja o banco e seus backups, que contêm os endereços e as chaves das assinaturas.

### Demonstração nos dois celulares

1. Abra a URL HTTPS e instale pelo menu do navegador ou por **Compartilhar → Adicionar à Tela de Início**. Abra pelo ícone e entre com duas contas da mesma família. Em **Hoje → Configurações → Notificações**, toque em **Ativar avisos** em cada aparelho. A escolha vale até desativar, sair ou expirar a sessão.
2. Com dados de teste, agende uma tarefa para Mel cinco minutos à frente no fuso da família, atribua a João e escolha dois minutos de antecedência. Confira a atualização em Hoje nos dois aparelhos. Com a tela bloqueada, confira o lembrete de João, sem nome, medicamento ou dose. Abra o aviso e consulte Hoje.
3. Registre a conclusão na conta de João. Confira o aviso de Ana e a autoria na agenda. Sem atribuição, o lembrete vai para todos os responsáveis ativos inscritos. As conclusões e atividades avulsas avisam os outros responsáveis uma vez por operação e aparelho.
4. Desative os avisos e recuse a permissão no navegador. Confira outra pendência. Em modo avião, verifique a indicação de desconexão e o bloqueio de gravações. Na outra conta, adie o aviso. Reconecte e confira o novo horário. Se um formulário estiver aberto, conclua ou feche a edição para ver a alteração. Nenhuma gravação é reenviada automaticamente.
5. Feche e reabra sem rede. Apenas a interface estática deve carregar. O [service worker](../internal/web/static/sw.js) guarda a página inicial sem dados, o JavaScript, os dois ícones e o manifesto. Uma tela que já estava aberta pode mostrar os últimos dados em memória, com aviso de desatualização.

### Diagnóstico

O [fluxo SSE](../internal/web/eventos.go) envia apenas `atualizar`. O cliente consulta Hoje ao receber o evento, ao voltar ao primeiro plano, na reconexão e a cada 30 segundos com a página visível. Em caso de desconexão, volta a verificar em quatro segundos. Para atualizar manualmente, toque em **DiÁUrio**. Isso preserva os rascunhos de cadastro de cão e pode descartar outras edições.

A [fila](../internal/avisos/fila.go) verifica os lembretes a cada dez segundos e grava as conclusões na transação da atividade. Um aviso vale 15 minutos. A cada tentativa, a fila confere a sessão e o vínculo ativo. Para lembretes, também confere o horário, a atribuição, a ausência de conclusão e se a série continua aberta. Uma reserva dura um minuto. Falhas de rede, HTTP 408, 429 e 5xx admitem até cinco tentativas no total. HTTP 404 ou 410 do provedor remove a assinatura. Os registros de fila são limpos um dia depois do vencimento.

```sh
docker compose logs --tail 100 app
docker compose exec db psql -U diaurio -c 'SELECT estado, count(*), min(proxima) FROM app.avisos GROUP BY estado'
```

Procure por `entrega de aviso`, status, atraso em segundos e tentativa. Um sucesso do provedor indica aceite. A entrega pode atrasar, falhar ou se repetir se o processo parar entre o envio e a gravação do resultado. O navegador usa o identificador da fila para substituir repetições da mesma notificação. Consulte Hoje antes de agir. O registro não comprova o cuidado físico.

O [teste de instalação](../tests/e2e/instalacao.cjs) usa um perfil temporário do Chrome, instala e remove a PWA e injeta dois eventos de push localmente. O [teste de família](../tests/e2e/familia.cjs) cobre sincronização, recusa e reconexão. Aguarde um minuto entre execuções do teste de família para respeitar o limite de cadastros e entradas. Os testes não substituem a demonstração em aparelhos reais.

## Etapa 8 • Despesas

Faça uma cópia do banco e dos arquivos antes de atualizar. Com o Compose configurado como na primeira execução, rode `docker compose up --build --wait`. A [migração 008](../migrations/008_despesas.sql) cria despesas e rateios. Reabra a PWA para carregar a nova interface. A reversão da migração é bloqueada se houver despesas. Para voltar à versão anterior com dados, restaure a cópia anterior em ambiente isolado e confira os lançamentos posteriores antes de trocar de instalação.

### Conferir um mês com duas contas

1. Em uma família de teste com três cães, abra **Hoje** com Ana e João. Abaixo dos cartões, confira o mês e o total inicial de R$ 0,00. Em **Ver gastos**, confira a mensagem de mês vazio.
2. Com Ana, toque em **Nova despesa**. Informe `90,02`, mantenha a data sugerida, escolha **Ração**, indique João em **Quem pagou**, marque os três cães e toque em **Salvar despesa**. A data sugerida e o limite de hoje seguem o fuso da família.
3. Confira R$ 90,02 nas duas telas. Em **Ver gastos**, veja quem pagou, quem registrou e as parcelas de R$ 30,01, R$ 30,01 e R$ 30,00. O desempate usa a ordem dos identificadores dos cães. Cada compra entra uma vez no total.
4. Com João, registre R$ 3,50 de petiscos só para Mel no último dia do mês anterior. O total atual deve continuar em R$ 90,02. Em **Ver gastos**, escolha o mês anterior e toque em **Consultar**. Confira a compra integral de Mel. Em outra família, confira que os lançamentos não aparecem.

O valor aceita vírgula ou ponto, até nove dígitos antes do separador e até duas casas decimais. Digite sem separar milhares. A compra é definitiva nesta versão. Confira os dados antes de salvar. Se perder a resposta, repita os mesmos dados no formulário ainda aberto. Reabrir gera uma nova chave e pode duplicar a despesa. Se já fechou o formulário, consulte o mês antes de tentar novamente.

O [contrato HTTP](../api/openapi.yaml) descreve `POST /despesas`, `GET /despesas?familia=…&mes=AAAA-MM` e o campo `gastos_centavos` de cada família em Hoje. O total corrente é atualizado com a consulta de Hoje. Para atualizar um extrato aberto, toque em **Consultar**. Compras retroativas de outros meses não alteram o total atual. O [teste de integração](../migrations/despesas_test.go) usa o mesmo instante em dois fusos na virada do ano e confere o primeiro e o último dia de janeiro.

## Etapa 9 • Piloto familiar

Consulte o [guia do piloto](piloto.md) para fazer uma cópia criptografada, restaurar o banco e as fotos em outro projeto e comparar as exportações. Não há migração nova. Faça o backup antes de atualizar com `docker compose up --build --wait`. Feche todas as abas da PWA e reabra. Em cada família, use **Atalhos da família → Mais → Baixar ZIP**. O arquivo contém dados privados.

Para executar o ensaio descartável com o Chrome, siga o [roteiro automatizado](piloto.md#ensaio-automatizado). A [demonstração nos dois celulares](#demonstração-nos-dois-celulares) continua necessária antes do uso real.
