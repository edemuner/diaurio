# DiÁUrio • plano de implementação v1

**15/12/2026 · Aprovado.** [Escopo completo](requisitos.md) · [Decisões e alternativas](decisoes.md)

## 1. Prioridade do produto

A primeira entrega deve responder, numa única tela, quais cães comeram hoje, quem serviu a última refeição, quando foi a última dose, quem passeou com eles e o que falta fazer. A consulta do último banho entra com higiene. O principal risco é que dois celulares mostrem a mesma pendência. A gravação definitiva cabe ao servidor. O aplicativo consegue evitar registros duplicados da mesma tarefa, mas não garante que duas pessoas não executem o cuidado físico.

## 2. Experiência e fluxos

Barra inferior com **Hoje**, **Cães**, **Agenda**, **Gastos** e **Mais**. Histórico no cartão de cada cão e visão conjunta em Hoje. Família e exportação em Mais. O botão **Configurações** abre as opções de instalação, notificações e [fuso horário da família](decisoes.md#política-de-fuso-da-família). Exemplo fictício da tela inicial de um celular em 15/12/2026 às 08:30.

    Hoje                              Família
    1 atrasada    2 pendentes    4 concluídas
    Luna • medicamento das 08:00      Revisar

    Luna                             Histórico
    Refeição  07:10 • Ana • 150 g
    Passeio   07:45 • João
    Última dose ontem 20:00 • Ana
    [Alimentação] [Passeio] [Medicamento]

    Bento • ainda sem refeição hoje
    Mel   • ainda sem refeição hoje
    [Registrar para vários]

    Próximo • passeio às 09:00 • João
    Dezembro • R$ 320,00

- **Primeiro uso planejado.** Criar conta e entrar automaticamente. Criar uma família ou entrar em uma existente por convite. Cadastrar os cães e compartilhar convite temporário de uso único. A segunda pessoa entra com a própria conta, confere o grupo e aceita. Ambos passam a ver o mesmo histórico.
- **Rotina.** Tocar na ação do cartão e salvar com hora atual e responsável autenticado. Meta de dois toques para passeio individual. Em lote, selecionar cães e conferir porções individuais. Mostrar o último registro de cada um e destacar possíveis repetições antes de salvar.
- **Medicação.** Cadastrar o tratamento conforme informado pelo responsável. Gerar horários por cão. Ao abrir um horário, buscar estado atualizado e mostrar cão, medicamento, dose, última administração e responsável. Oferecer “Vou administrar” para sinalizar aos demais quem assumiu. Confirmar somente depois de realizar. Se houver interrupção, manter o estado visível até reconciliação explícita. Nunca concluir por tempo decorrido. Uma dose por confirmação.
- **Agenda.** Escolher cão, responsável, início, repetição diária, semanal ou por intervalo, fim opcional e antecedência. Adiar altera o próximo aviso daquela ocorrência, preservando o horário original. Concluir atualiza Hoje e o histórico. Exibir atrasadas de dias anteriores.
- **Gastos.** Informar valor total, data, categoria, pagador e cães. Uma compra de R$ 90,00 para três cães soma R$ 90,00 no mês. Proposta de rateio igual, distribuindo centavos restantes por ordem estável.
- **Acessibilidade.** Priorizar controles grandes, rótulos visíveis, foco previsível após atualizações, contraste nos dois temas e leitura por tecnologia assistiva. Exibir estados vazio, salvando, erro e desconectado sem sugerir sucesso prematuro.

## 3. Organização proposta

Desde a etapa 3.3, um binário Go serve o HTML inicial, CSS, JavaScript e a API JSON na mesma origem, conforme [D17](decisoes.md). Os adaptadores HTTP chamam os mesmos serviços de aplicação. Cada domínio mantém suas regras e consultas SQL. A camada de apresentação agrega leituras para Hoje. Agenda cria ocorrências, rotina registra execuções e saúde valida vínculos com tratamentos. Uma transação coordena a conclusão. Sem chamadas HTTP internas.

    cmd/diaurio/            inicialização e comandos administrativos
    internal/
      familia/              contas, sessões, membros e convites
      caes/                 perfis e pesagens
      rotina/               atividades e histórico
      saude/                medicamentos e tratamentos
      agenda/               recorrências, ocorrências e atribuições
      avisos/               fila, Web Push e eventos SSE
      despesas/             lançamentos e rateios
      exportacao/           dados e fotos de uma família em ZIP
      web/                  rotas, autenticação HTTP e composição de Hoje
      infra/                configuração, conexão e arquivos
    web/{templates,static}/ componentes, CSS, JavaScript e PWA
    migrations/             evolução versionada do PostgreSQL
    api/                    contrato OpenAPI
    tests/e2e/              cenários em dois navegadores
    deploy/                 Dockerfile, Compose e operação
    docs/                   estado, requisitos, plano, decisões e operação
    .agents/skills/diaurio/ instruções da skill

Criar pastas à medida que houver funcionalidade. Exemplos de API sob /api/v1/familias/{id} incluem GET /hoje, POST /atividades, POST /ocorrencias/{id}/conclusao e POST /despesas. Documentar esquemas, paginação do histórico, chave de idempotência e erros previsíveis. Conflito de conclusão retorna HTTP 409 com o estado atual para um membro autorizado.

## 4. Modelo relacional proposto

Cada tabela de negócio pertence a uma família. Usar UUID, chaves estrangeiras compostas com familia_id para impedir vínculos cruzados, índices por família, cão e data, e restrições de valores positivos quando aplicáveis.

| Entidades | Campos centrais e relações |
|---|---|
| usuarios, sessoes | E-mail único, nome, hash da senha. Usuário 1:N sessões com token em hash, validade e revogação |
| familias, membros, convites | Nome e fuso IANA. Usuários N:N famílias via membros com papel e estado. Família 1:N convites com token em hash, expiração e aceite |
| caes, pesagens, arquivos | Família 1:N cães com dados do perfil e foto privada. Cão 1:N pesos em gramas com data. Peso atual pela última medição e idade pela data de nascimento |
| medicamentos, tratamentos | Medicamento 1:N tratamentos. Cada tratamento pertence a um cão e contém dose decimal, unidade, início e fim opcional. Frequência na tarefa vinculada |
| tarefas, ocorrencias | Tarefa por cão com tipo, regra, fuso, responsável opcional, antecedência e eventual tratamento. Tarefa 1:N ocorrências com instante previsto, estado, membro que assumiu e aviso adiado. Unicidade por tarefa e instante original |
| operacoes, atividades | Operação com autor, chave única por família e autor, hash do pedido e resultado. Operação 1:N atividades, uma por cão, com tipo, instante real, responsável, notas, gramas ou dose e unidade registradas. Ocorrência 0..1 atividade por vínculo único. Atividade avulsa sem ocorrência |
| despesas, rateios | Família 1:N despesas com data local, centavos BRL, categoria e pagador. Despesas N:N cães via rateios em centavos cuja soma deve fechar na transação |
| assinaturas, avisos | Membro 1:N dispositivos. Fila por ocorrência ou atividade, destinatário, canal e versão do evento, com prazo, tentativas e estado de envio |

Guardar instantes em UTC e calcular hoje pelo fuso da família. Iniciar a família em `America/Sao_Paulo` conforme D39. Cada tarefa guarda o fuso da família no momento do agendamento. Usar esse fuso ao gerar novas ocorrências e interpretar a data final da série, mesmo após uma troca de fuso da família. Separar data civil de nascimento e despesa de instantes. Diferenciar horários fixos locais de intervalos decorridos. Alterações de recorrência afetam apenas o futuro pendente. Ao [encerrar uma série (D45)](decisoes.md#encerramento-de-séries), suspender as pendências previstas a partir do corte, inclusive. Manter os atrasos visíveis e interromper os lembretes de toda a série. Preservar o histórico de doses mesmo se a prescrição mudar.

## 5. Consistência, privacidade e operação

1. Autenticar, conferir vínculo ativo e permissão em cada acesso, inclusive arquivos e eventos. Proposta de administrador para convites e gestão de membros, com cuidados e despesas compartilhados. Sessão em cookie Secure, HttpOnly e SameSite, proteção CSRF, limite de tentativas e validação de uploads. Não registrar tokens nem conteúdo clínico nos logs.
2. Em uma transação, validar a chave de reenvio, bloquear as ocorrências em ordem estável e verificar o estado atual. Assumir uma dose usa transição condicional exclusiva. Ao concluir, inserir atividade, atualizar ocorrência e enfileirar avisos juntos. Reenvio idêntico recupera o resultado. Mesma chave com conteúdo diferente gera conflito. Em lote com conflito, desfazer o lote e indicar quais cães revisar.
3. Para refeição avulsa, serializar a consulta e gravação por cão. Se existir outra recente, mostrar autor e horário e pedir confirmação explícita vinculada ao último registro. Janela inicial sugerida de 30 minutos, ajustável. Para medicamentos usar a ocorrência do tratamento, sem janela arbitrária.
4. Após confirmação, avisar os celulares para recarregar dados autorizados. Ao retomar o app ou reconectar, buscar estado atual. Cache do service worker limitado a recursos estáticos. Antes de enviar lembrete, conferir conclusão, adiamento e acesso. Ocultar detalhes sensíveis da tela bloqueada por padrão.
5. Gerar ocorrências em horizonte móvel com reposição após reinício. Monitorar falhas de envio e atraso da fila. Configurar por ambiente e manter segredos fora do Git. Fazer backup diário criptografado de banco e arquivos fora do servidor, com pausa coordenada de escritas. Proposta de retenção de 30 dias. Restaurar em ambiente isolado e conferir vínculos e anexos. Exportar JSON, CSV e arquivos apenas da família autorizada.

## 6. Roadmap e critérios de aceite

Cada linha deve resultar em uma demonstração reproduzível.

| Etapa | Evidência para avançar |
|---|---|
| 1. Fundação | Compose sobe em ambiente limpo, migra banco vazio, verifica saúde e roda testes. Guia local, logs estruturados e contrato HTTP inicial disponíveis |
| 2. Contas e família | Duas contas compartilham um grupo. Convite expirado ou reutilizado falha. Terceira conta de outra família não acessa os dados |
| 3. Cães e Hoje | Cadastrar três perfis com fotos e pesagens. Ver cartões, idade e estado vazio em tela pequena nos dois temas |
| 3.1. Observabilidade básica para testes locais | Provocar um 400 no cadastro, identificar o motivo no log pelo ID da resposta, corrigir o campo e confirmar o 200 |
| 3.2. Feedback visual e validação | Identificar e corrigir o erro junto ao campo em tela pequena, com foco e destaque nos dois temas |
| 3.3. Migração para JavaScript e JSON | Completar os fluxos existentes pelo cliente JS e inspecionar respostas JSON de sucesso e erro sem recarregar a página |
| 4. Rotina e histórico | Registrar refeição para três cães e passeio para um. Conferir autoria no segundo celular, alerta de repetição e reenvio sem duplicação |
| 5. Agenda | Criar tarefa recorrente, atribuir, adiar e concluir. Reiniciar servidor sem duplicar ocorrências. Conferir virada do dia |
| 6. Medicamentos | Criar tratamento com término. Dois celulares disputam a mesma dose. Apenas um assume e apenas uma administração aparece no histórico |
| 7. PWA e avisos | Instalar nos aparelhos da família, testar offline, reconexão, lembrete antecipado e aviso de conclusão. Recusar push e continuar vendo pendências |
| 8. Despesas | Registrar compra compartilhada, verificar rateio de centavos e total mensal na virada do mês |
| 9. Piloto familiar | [Restaurar backup em instalação limpa, comparar exportação, testar acessibilidade e reproduzir um dia completo com duas contas e três cães](piloto.md) |

### Etapa 3.1 • Observabilidade básica (verificada localmente e no GitHub Actions)

Conforme [D15](decisoes.md), usar o slog existente para registrar método, padrão da rota, status, duração em milissegundos e ID da requisição. Devolver o mesmo ID em `X-Request-ID`. Para erros de validação do cadastro, incluir campo e código estável do motivo, como `senha_curta`. Omitir valores enviados, parâmetros da URL, cookies, tokens e dados pessoais.

Para validar, acompanhar `docker compose -f deploy/compose.yaml logs -f app` em ambiente descartável. Enviar uma senha curta com dados fictícios, conferir a mensagem na tela e localizar o evento pelo ID na aba Rede. Repetir com senha válida e conferir o sucesso com outro ID. Testar que os logs não contêm os dados enviados.

### Etapa 3.2 • Feedback visual e validação (verificada localmente)

Conforme [D16](decisoes.md), definir componentes visuais reutilizáveis na etapa 3.3. Distinguir erro, atenção, sucesso e informação por texto, ícone e cores com contraste adequado. Associar a mensagem ao campo inválido, destacar a borda e focar o primeiro erro. Exibir falhas gerais perto da ação. Preservar entradas seguras sem devolver senhas.

Validar o cadastro a 375 × 760 nos temas claro e escuro. Conferir navegação por teclado, leitura do aviso por tecnologia assistiva e ausência de mensagem antiga após a correção. Veja o [roteiro de teste](local.md) e as [verificações da etapa](STATUS.md).

### Etapa 3.3 • JavaScript e API JSON (verificada localmente)

Conforme [D17](decisoes.md), migrar cadastro, entrada, saída, famílias, convites, Hoje, perfis, fotos e pesagens. Aplicar o mesmo padrão aos fluxos futuros.

1. Documentar no [OpenAPI](../api/openapi.yaml) as operações, os códigos HTTP e os esquemas de sucesso e erro. Reaproveitar o código de motivo da etapa 3.1. Exemplo de resposta HTTP 400 ao cadastro com senha curta (ID no cabeçalho `X-Request-ID`).

   ```json
   {"code":"senha_curta","field":"senha","message":"Use uma senha de pelo menos 8 caracteres."}
   ```

2. Usar JavaScript com `fetch` para enviar e receber dados em JSON. Manter `multipart/form-data` para envio de fotos e a resposta binária para leitura autorizada. O cliente apresenta as mensagens da etapa 3.2, trata falhas de rede e atualiza os dados exibidos sem recarregar a página.
3. Preservar as regras no Go, a proteção de origem, os cookies de sessão, os links de convite, o isolamento por família e as chaves de reenvio. Atualizar os testes HTTP, o Playwright e o guia local junto com a migração.

Para aceitar, conferir no navegador o 400 do cadastro e o sucesso após correção. Cruzar cada resposta com seu log. Testar dois responsáveis e três cães, uma terceira conta isolada, autorização das fotos, autoria, data local, aceite concorrente de convite e reenvio de pesagem sem duplicação.

### Verificações gerais

**Testes contínuos.** Usar testes de tabela em Go com relógio controlado para idade, recorrência, fuso, dose e rateio. Rodar integração com PostgreSQL real, duas conexões concorrentes, migrações e falha induzida no meio do lote. Testar rotas com httptest e fluxos com Playwright em dois contextos. Executar go test -race e testes de integração na integração contínua. Validar push e instalação em celulares reais antes do piloto.

### Organização das pendências

O [roteiro de execução](execucao.md) propõe a ordem, o esforço e as dependências por sessão para D28 a D36 e para as validações restantes das etapas 7 e 9. Consulte o [estado atual](STATUS.md) para retomar o trabalho.

### A1 • DBeaver local

Conforme [D28](decisoes.md), configurar o serviço `db` em `deploy/compose.override.yaml` com o mapeamento `127.0.0.1:15432:5432`. Atualizar o [guia local](local.md) para carregar os dois arquivos do Compose explicitamente e documentar a conexão pelo DBeaver sem incluir senhas.

Para aceitar, liberar a porta usada pelo encaminhador temporário e iniciar o ambiente de desenvolvimento sem o contêiner auxiliar. Consultar `app.caes` pelo DBeaver com banco e usuário `diaurio`. Repetir após reiniciar o ambiente, conferir a preservação dos dados e a resposta de `/healthz`. Verificar que apenas o endereço de loopback publica a porta no desenvolvimento e que o Compose base continua sem publicar a porta do banco.

### A2 a A4 • Mensagens de erro

1. **Mostrar somente o erro da tentativa atual ([D29](decisoes.md)).** Ao iniciar uma tentativa em **Entrar** ou **Primeiro acesso**, limpar o alerta anterior e as marcações de erro do campo, inclusive se a validação ocorrer no navegador. Preservar os dados seguros já digitados e avisos independentes, como a falta de conexão. No teste de navegador, falhar no login e depois no cadastro, repetir na ordem inversa e conferir que só o erro atual está visível e recebe foco. Após o sucesso, nenhum erro anterior deve permanecer.
2. **Explicar causas conhecidas ([D30](decisoes.md)).** Identificar no servidor o conflito específico de e-mail duplicado em `POST /cadastro`. Vincular a resposta HTTP 409 ao campo de e-mail e orientar a pessoa, por exemplo, “Este e-mail já está cadastrado. Entre com ele ou use outro e-mail para criar uma conta.” Revisar as demais mensagens genéricas e usar a causa confirmada em cada operação. Se a causa for desconhecida, orientar o próximo passo sem especular. Atualizar o [contrato HTTP](../api/openapi.yaml) e testar na API e no navegador que a mensagem corresponde ao motivo e que outros conflitos 409 mantêm suas próprias orientações.

### A5 e A6 • Cadastro e senha

1. **Entrar automaticamente após o cadastro ([D31](decisoes.md)).** Iniciar a sessão na resposta de sucesso de `POST /cadastro`. Abrir Hoje sem pedir as credenciais novamente. Se houver convite pendente, abrir a confirmação da família e aguardar o aceite. Testar na API e no navegador os dois caminhos, a sessão após recarregar a página e a saída. Verificar que um cadastro recusado, inclusive por e-mail duplicado, não cria sessão.
2. **Aceitar senhas de 8 a 50 caracteres ([D32](decisoes.md)).** Atualizar a validação compartilhada pelo cadastro e pela redefinição, o rótulo e as mensagens. Nos dois fluxos, testar a aceitação de 8 e 50 caracteres e a recusa de 7 e 51, incluindo acentos e emojis. Conferir que uma senha anterior com mais de 50 caracteres continua válida para entrar.

Em cada entrega, atualizar o [contrato HTTP](../api/openapi.yaml), os testes e os exemplos do [guia local](local.md), inclusive o roteiro de diagnóstico com 7 caracteres como exemplo de senha curta.

### Tarefas seguintes • Configurações e primeiro uso

1. **Criar a página Configurações ([D33](decisoes.md), [B1 concluída](STATUS.md)).** Oferecer um botão visível em Hoje, mesmo sem família, e um caminho de volta. Retirar de Hoje a seção de instalação e avisos. Na nova página, explicar separadamente como instalar o aplicativo e como receber lembretes e avisos de cuidados. Conferir os estados de instalação e de permissão, inclusive quando o servidor não envia notificações.
2. **Mover o fuso para Configurações ([D34 e D39](decisoes.md#política-de-fuso-da-família), [B4 concluída](STATUS.md)).** Criar a família só com o nome. Mostrar a família e o fuso a todos os membros ativos. Permitir a alteração apenas a administradores ativos daquela família. Explicar que a mudança afeta a exibição e os novos agendamentos. Indicar o fuso original junto à data final de um tratamento quando for diferente do atual. Testar duas famílias na virada do dia e do mês, com uma alteração em apenas uma delas. Conferir o histórico, os gastos, a reposição de horários, as doses assumidas e os avisos adiados e em fila.
3. **Destacar Cadastrar cão ([D35](decisoes.md), [B5 concluída](STATUS.md)).** Sem família, mostrar a ação e explicar que uma pessoa pode criar a própria família ou entrar por convite. Após a escolha, levar ao cadastro com a família identificada. Para membros ativos, oferecer acesso direto, inclusive a quem não administra a família. Conferir com zero, um e três cães, com agenda cheia e com duas famílias. Evitar que seja preciso percorrer todos os cartões e gastos.

### Tarefas seguintes • Revisão de usabilidade

Conforme [D36](decisoes.md), a [fila de usabilidade](usabilidade.md) reúne os tickets, as evidências e os critérios de aceite. Começar pelas seis melhorias de prioridade alta (U01 a U06) e seguir com as sete de prioridade média (U07 a U13). Coordenar U04 com as configurações de avisos de D33 e U07 com o acesso aos cães de D35.

Nos testes H01 e H02, observar dois responsáveis com três cães fictícios. Registrar os resultados antes de decidir se a seleção inicial dos cães ou o nome do histórico deve mudar.

## 7. Depois do MVP

1. Higiene, atividades extras e peso. Conferir último banho por cão e gráfico com medições fora de ordem.
2. Saúde ampliada e calendário filtrável. Associar consulta, documento privado, vacina e retorno. Verificar filtros e lembretes.
3. Finanças completas. Conferir recorrência, comprovantes e relatórios anuais contra os lançamentos.
4. Estoque. Associar produto e lote à rotina. Uma refeição de 150 g baixa 150 g uma única vez, mesmo após reenvio. Testar estorno, validade, histórico de preços e previsão baseada em consumo observado.
