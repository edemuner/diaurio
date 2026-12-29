# Estado do DiÁUrio

Atualizado em 29/12/2026.

**Plano v1 aprovado em 15/12/2026.** Etapas 1, 3.1, 3.2, 3.3, 4, 5, 6, 7 e 8 verificadas localmente e no GitHub Actions. Etapas 2 e 3 verificadas localmente. Etapa 9 com ensaio local e integração no GitHub Actions. Faltam a demonstração da etapa 7 nos celulares da família e a configuração operacional do piloto.

## Planejamento da execução

Em 18/12/2026, o [roteiro de execução](execucao.md) dividiu a fila em 45 sessões estimadas em 70–125 horas de trabalho ativo, incluindo validações com os responsáveis e operação do piloto. O bloco A e as sessões B1, B3, B4, B5, C1, C2, C4, C5, C6 e C7 foram verificados localmente e no GitHub Actions. B2 definiu a política de fuso e B3 aplicou a regra no servidor e na API. B4 levou o ajuste para Configurações e B5 destacou o cadastro de cães. C1 protegeu os rascunhos do cadastro. C2 concluiu U01 com a confirmação de descarte. C3 definiu as [regras de encerramento de séries](decisoes.md#encerramento-de-séries). C4 implementou a gravação do encerramento e interrompeu a reposição das séries encerradas. C5 aplicou o corte aos horários já gerados. C6 suspendeu os lembretes das séries encerradas. C7 concluiu U02 com a confirmação em Hoje e a rota de encerramento. O próximo passo proposto é **C8 (U03)**.

A consulta ao GitHub Actions confirmou a etapa 3.1 e não retornou execuções de push para os commits das etapas 2 e 3.

## C7 • Encerramento de séries em Hoje

Em 29/12/2026, partimos de `5e36d6f` conforme [D45 e D49](decisoes.md#detalhes-de-implementação-de-c7). Cerca de oito minutos até a verificação local. U02 concluído. A [agenda](../internal/web/app.js) pede confirmação para encerrar uma série de tarefas ou de doses por `POST /tarefas/encerrar`. Sem nova migração. Veja o [guia local](local.md#encerrar-uma-série-em-c7) e o [OpenAPI 0.15.0](../api/openapi.yaml).

- No [teste de encerramento](../tests/e2e/encerramento.cjs) em dois perfis do Chrome a 320 × 680, Ana cancelou a ação e depois disputou com João o encerramento de uma tarefa semanal. A confirmação de João prevaleceu. A outra série de mesmo nome manteve o aviso. Ana registrou a conclusão do atraso. Encurtamos o texto para manter a confirmação visível nesse exemplo. Nos temas claro e escuro, o axe-core não apontou violações nas regras verificadas na janela de confirmação.
- A reserva de João para as 23h30 bloqueou o encerramento de um tratamento por intervalo. João liberou a dose. Ana confirmou novamente e recuperou a mesma operação após perder a resposta. João revisou, assumiu e registrou a dose atrasada. Após reiniciar a aplicação, os dois viram as duas atividades no histórico de Mel com horários e autoria.
- O [teste de integração](../migrations/corte_test.go) conferiu identificação da série, permissão, horário local da reserva, reenvio e conflito. Sem permissão e em outra família, a resposta foi idêntica à de série inexistente. Passaram três execuções de `TestFamilias/Corte` e `TestFamilias/Encerramento` com detector de corridas.
- No [teste de família](../tests/e2e/familia.cjs), ajustamos a seleção de **Registrar para vários** para distinguir o botão do título da janela. Passaram os cenários com três cães, duas contas responsáveis e uma terceira isolada, além da [instalação](../tests/e2e/instalacao.cjs) com troca do cache de 15 para 16.
- Passaram `sh deploy/check.sh` com PostgreSQL 17, detector de corridas, reinício e saúde 200, 503 e 200, `go vet ./...`, formatação Go, sintaxe JavaScript, validação do OpenAPI, links locais e `git diff --check`. Os ensaios usaram ambientes descartáveis. O Docker Desktop local permanece na migração 008.
- A [execução 52613751309](https://github.com/edemuner/diaurio/actions/runs/52613751309) do GitHub Actions passou no commit `4e38162` com `sh deploy/check.sh`. Os testes no Chrome foram locais.

## C6 • Lembretes de séries encerradas

Em 29/12/2026, partimos de `c37f20a` conforme [D45 e D48](decisoes.md#detalhes-de-implementação-de-c6). Cerca de cinco minutos até a verificação local. A [fila](../internal/avisos/fila.go) verifica se a série continua aberta ao criar cada lembrete e antes de cada envio. Sem mudança de banco ou API. U02 continua aberto. Veja o [guia local](local.md#lembretes-de-séries-encerradas-em-c6).

- No [teste de avisos](../migrations/avisos_test.go), simulamos falha temporária em duas séries diárias iguais. Ana encerrou uma delas e reenviou o pedido. A fila cancelou a nova tentativa dessa série e deixou de enfileirar o lembrete adiado de uma pendência anterior ao corte. O aviso da conclusão antecipada de João chegou a Ana e João recebeu o lembrete da outra série. Passaram cinco execuções seguidas de `TestFamilias/Avisos` com PostgreSQL 17 e detector de corridas.
- Em três execuções adicionais com uma cópia temporária do teste, encerramos uma série sem responsável designado durante o envio ao primeiro aparelho. A fila registrou o primeiro envio e cancelou o do segundo aparelho. Todos os envios foram simulados.
- Passaram `sh deploy/check.sh` com dois responsáveis, três cães, outra família, reinício e saúde 200, 503 e 200, `go vet ./...`, formatação Go, links locais e `git diff --check`.
- A [execução 52610661270](https://github.com/edemuner/diaurio/actions/runs/52610661270) do GitHub Actions passou no commit `c9c1a25` com `sh deploy/check.sh`. O ensaio de encerramento durante o envio foi local.

## C5 • Horários já gerados

Em 29/12/2026, partimos de `7e5ff6f` conforme [D45 e D47](decisoes.md#detalhes-de-implementação-de-c5). Cerca de seis minutos até a verificação local. A [agenda](../internal/agenda/ocorrencias.go) aplica o corte em Hoje, na revisão de doses e nas ações. Sem nova migração. A operação de encerramento permanece interna e U02 continua aberto. Veja o [guia local](local.md#horários-já-gerados-em-c5).

- No [teste de corte](../migrations/corte_test.go), Ana e João viram o atraso de uma série encerrada às 23h30 de São Paulo. O aviso adiado para depois do corte ficou no histórico. O horário exato do corte e as pendências posteriores desapareceram de Hoje. A conclusão antecipada de João e outra série de mesmo nome permaneceram visíveis.
- Conferimos o bloqueio de novos adiamentos e de ações com versão antiga. Após atualizar, João registrou a conclusão da tarefa atrasada e passou pela reserva, liberação e confirmação de uma dose anterior ao corte. Uma dose suspensa retornou 409 e a conta de outra família recebeu 404.
- Passaram cinco execuções seguidas de `TestFamilias/Corte` com detector de corridas e PostgreSQL 17, incluindo reenvio e disputas do encerramento com reserva e confirmação de dose.
- Passaram `sh deploy/check.sh` com duas contas responsáveis, três cães, outra família, reinício e saúde 200, 503 e 200, `go vet ./...`, formatação Go, validação do [OpenAPI 0.14.0](../api/openapi.yaml), links locais e `git diff --check`.
- A [execução 52608588829](https://github.com/edemuner/diaurio/actions/runs/52608588829) do GitHub Actions passou no commit `dd4f977` com `sh deploy/check.sh`.

## C4 • Encerramento no serviço da agenda

Em 27/12/2026, partimos de `dcf5f81` conforme [D45 e D46](decisoes.md#detalhes-de-implementação-de-c4). Cerca de sete minutos até a verificação local. A [migração 009](../migrations/009_encerramento.sql) e o [serviço da agenda](../internal/agenda/encerramento.go) registram corte e autoria e impedem novas repetições. O encerramento ainda não está disponível por HTTP ou na interface. U02 permanece aberto. Veja o [guia de atualização e recuperação](local.md#encerramento-de-séries-em-c4).

- Os [testes de integração](../migrations/encerramento_test.go) verificaram criador, administrador, atribuição sem autoria, perda de acesso, isolamento, exclusão de ocorrências únicas e reenvio simultâneo e tardio. Na disputa entre dois responsáveis, apenas um encerramento atualizou a revisão.
- Simulamos uma reposição atrasada até o horário exato de uma repetição diária às 23h30 de São Paulo. Foram gerados apenas os horários anteriores ao corte. Em uma série semanal, confirmamos no PostgreSQL que a reposição aguardou o bloqueio e deixou de gerar horários após o encerramento.
- Em um tratamento por intervalo com fim definido, uma reserva atrasada e outra futura bloquearam o encerramento. João liberou a primeira e registrou a conclusão da segunda. O encerramento por Ana preservou a autoria da atividade e a data final.
- Em banco descartável com dados fictícios da versão 008, a atualização preservou as séries. O SQL de reversão funcionou antes de haver encerramentos e foi bloqueado depois. Reiniciar o PostgreSQL e a aplicação preservou cortes, operações e quantidades de ocorrências.
- Passaram três execuções seguidas do teste de encerramento com detector de corridas, `sh deploy/check.sh` com PostgreSQL 17, duas contas responsáveis, três cães, outra família, reinício e saúde 200, 503 e 200, além de `go vet ./...`, formatação Go, links locais e `git diff --check`.
- A [execução 52189606096](https://github.com/edemuner/diaurio/actions/runs/52189606096) do GitHub Actions passou no commit `b404121` com `sh deploy/check.sh`. O ensaio de atualização da versão 008 e reversão foi local.

## C3 • Encerramento de séries

Em 27/12/2026, a partir de `7289316`, preparamos a proposta de C3 conforme D44. O solicitante aprovou as [quatro regras em D45](decisoes.md#encerramento-de-séries). Quem criou a série ou um administrador poderá encerrá-la com efeito imediato, desde que tenha vínculo ativo com a família. Atrasos continuarão visíveis sem lembretes. Qualquer dose assumida bloqueará o encerramento até que quem a assumiu confirme ou libere a reserva. Cerca de três minutos de análise, ensaio local e documentação. A ação de encerrar ainda não existe no aplicativo. Sem mudança de código, API ou banco do projeto.

- Passou `go test -race -count=1 ./...` com PostgreSQL 17 descartável. Os [testes de integração](../migrations/familia_test.go) cobriram dois responsáveis, três cães, outra família, autoria, data local, concorrência e reenvio.
- Em uma cópia temporária do [teste de avisos](../migrations/avisos_test.go), criamos uma tarefa diária e simulamos falha na entrega. Definimos apenas `tarefas.proxima` como nula e pedimos reposição 20 dias à frente. Os oito horários futuros permaneceram. Ana e João ainda viram o primeiro em Hoje. Bia, de outra família, não teve acesso. A fila repetiu o envio simulado e João conseguiu registrar a conclusão antecipada.
- No [teste de medicamentos](../migrations/medicamentos_test.go), verificamos também que um tratamento com fim definido já tinha `proxima` nula e uma dose assumida. Esse campo indica se falta gerar horários. Para distinguir o encerramento explícito, será preciso registrar a decisão separadamente e conferir os horários já gerados e a fila.
- Passaram os links locais e `git diff --check`. A [execução 52183581975](https://github.com/edemuner/diaurio/actions/runs/52183581975) do GitHub Actions passou no commit `9204ffb` com `sh deploy/check.sh`. Os ensaios verificaram o comportamento de partida. Os testes do encerramento ficam para C4 a C7.

## C2 • Confirmação de descarte

Em 27/12/2026, partimos de `94bd7fb` conforme [D43](decisoes.md). Cerca de cinco minutos até a verificação local. Sem alteração da API ou do banco. Veja o [guia local](local.md#fechar-uma-janela-em-edição).

- Na [PWA](../internal/web/app.js), **Fechar** e Esc pedem confirmação quando há alterações. **Continuar editando** ou Esc na confirmação preserva o formulário. **Descartar** fecha a janela. Para retomar o cadastro de cão depois de um passeio, escolha **Guardar rascunho**. A guarda era automática em C1.
- No [teste de cães](../tests/e2e/caes.cjs), uma foto sozinha acionou a confirmação. Conferimos o foco, o descarte de um cadastro retomado, a troca da chave após descarte, a retomada por família, o passeio de outro responsável, o reenvio após perda da resposta e a perda de sessão com a confirmação aberta.
- No [teste da família](../tests/e2e/familia.cjs), conferimos seleção desfeita, erro de adiamento, notas da dose, fechamento após sucesso, falta de conexão, atualização remota e descarte de uma tarefa. Ajustamos o teste para localizar **Descartar** pelo papel de botão. Passaram também autoria, data local, concorrência, isolamento e exportação com dois responsáveis, três cães e outra família.
- Passaram os testes de [acesso](../tests/e2e/acesso.cjs), [Configurações](../tests/e2e/configuracoes.cjs), [fuso](../tests/e2e/fuso.cjs) e [instalação](../tests/e2e/instalacao.cjs) com atualização do cache de 14 para 15. Em ensaio adicional no Chrome, verificamos janelas sem alterações, Esc durante o envio e a confirmação no cadastro e nas despesas a 320 × 680 nos dois temas. O axe-core não apontou violações nas regras verificadas.
- Passaram `sh deploy/check.sh` com PostgreSQL 17, detector de corridas, reinício e saúde 200, 503 e 200, `go vet ./...`, formatação Go, sintaxe JavaScript, links locais e `git diff --check`. No Docker Desktop, atualizamos apenas a aplicação e conferimos o binário, a saúde, o HTML, o JavaScript e o service worker. O contêiner do banco foi preservado.
- A [execução 52182092906](https://github.com/edemuner/diaurio/actions/runs/52182092906) do GitHub Actions passou no commit `0d52cb0` com `sh deploy/check.sh`. Os testes de navegador foram locais.

## C1 • Rascunhos de cadastro de cão

Em 26/12/2026, partimos de `b02e5b7` conforme [D42](decisoes.md). Cerca de seis minutos até a verificação local. Sem alteração da API ou do banco. Veja o [guia local](local.md#cadastrar-um-cão).

- A [PWA](../internal/web/app.js) guarda um rascunho por família na memória da aba. **Fechar** e Esc permitem registrar um passeio e retomar o cadastro em **Cadastrar cão**. Antes de reabrir, o aplicativo confere a conta e a família. Recarregar a página ou perder a sessão apaga os rascunhos.
- No [Chrome](../tests/e2e/caes.cjs), reproduzimos a perda do nome após registrar o passeio na versão de partida. Com a correção, João retomou o nome, a foto, o sexo, as notas e a chave de reenvio. O passeio de Ana chegou por SSE durante a edição sem tirar o foco das notas. Após perder a resposta, João reenviou o cadastro e a família passou de três para quatro cães. O rascunho da outra família permaneceu disponível.
- Conferimos a perda da sessão e a troca direta de conta na mesma família. Em ensaio adicional, simulamos a remoção do vínculo em Hoje e só o rascunho daquela família desapareceu. A 320 × 680, conferimos a janela nos temas claro e escuro. O axe-core não apontou violações nas regras verificadas.
- Passaram os testes de [acesso](../tests/e2e/acesso.cjs), [Configurações](../tests/e2e/configuracoes.cjs), [fuso](../tests/e2e/fuso.cjs), [família](../tests/e2e/familia.cjs) e [instalação](../tests/e2e/instalacao.cjs). Conferimos autoria, data local, concorrência, isolamento, reconexão e atualização do cache da versão 13 para a 14.
- Passaram `sh deploy/check.sh` com PostgreSQL 17, detector de corridas, reinício e saúde 200, 503 e 200, `go vet ./...`, formatação Go, sintaxe JavaScript, links locais e `git diff --check`. No Docker Desktop, atualizamos apenas a aplicação e conferimos o binário, a saúde e os arquivos servidos. O contêiner do banco foi preservado.
- A [execução 51968675264](https://github.com/edemuner/diaurio/actions/runs/51968675264) do GitHub Actions passou no commit `547926c` com `sh deploy/check.sh`. Os testes de navegador foram locais.

## B5 • Cadastro de cães

Em 26/12/2026, conforme [D41](decisoes.md), o agente de B5 partiu de `8d724c1` e trabalhou cerca de seis minutos em paralelo com B4. Integramos a mudança sobre `9772012`. Sem migração de banco. Veja o [guia local](local.md#cadastrar-um-cão).

- **Cadastrar cão** aparece no primeiro acesso e antes da agenda de cada família. Quem participa de várias famílias pode ir diretamente a uma delas pelo topo. O formulário identifica a família, inclusive ao escolher **Criar família e cadastrar cão** ou **Aceitar e cadastrar cão**. A [API](../api/openapi.yaml) devolve o identificador ao criar a família ou aceitar o convite.
- No [Chrome](../tests/e2e/caes.cjs), conferimos dois responsáveis, membro sem administração, convite em outra aba, zero, um e três cães, seis pendências, duas famílias, teclado e foco. A 320 × 680, corrigimos a quebra do botão Fechar e conferimos os dois temas. O axe-core não apontou violações nas regras verificadas. Na versão de B5, fechar o cadastro ainda apagava o rascunho. C1 corrigiu essa perda.
- Na versão integrada, passaram os testes de [acesso](../tests/e2e/acesso.cjs), [Configurações](../tests/e2e/configuracoes.cjs), [fuso](../tests/e2e/fuso.cjs), [cães](../tests/e2e/caes.cjs), [família](../tests/e2e/familia.cjs) e [instalação](../tests/e2e/instalacao.cjs). Conferimos o cache da versão 13, fotos, pesagens, autoria, data local, reenvio, isolamento, agenda, gastos, reconexão e exportação.
- Passaram `sh deploy/check.sh` com PostgreSQL 17, detector de corridas, reinício e saúde 200, 503 e 200, `go vet ./...`, formatação Go, sintaxe JavaScript, OpenAPI 0.13.0, links e `git diff --check`. No Docker Desktop, atualizamos apenas a aplicação. Conferimos o mesmo binário do ensaio, saúde 200, HTML, JavaScript e service worker. O contêiner do banco foi preservado.
- A [execução 51891577946](https://github.com/edemuner/diaurio/actions/runs/51891577946) do GitHub Actions passou no commit `c9cf8fb` com `sh deploy/check.sh`. Os testes de navegador foram locais.

## B4 • Fuso em Configurações

Em 26/12/2026, conforme [D41](decisoes.md), os agentes de B4 e B5 partiram de `8d724c1` em paralelo. B4 levou cerca de seis minutos até a verificação local. Sem migração. Veja o [guia local](local.md#fuso-horário-da-família) e o [contrato HTTP](../api/openapi.yaml).

- Nova família pede apenas o nome. Em Configurações, todos os membros ativos consultam o fuso e só administradores ativos podem alterá-lo. A agenda indica o fuso original ao lado da data final quando ele difere do atual.
- No [Chrome](../tests/e2e/fuso.cjs), conferimos duas famílias, duas contas, permissões, erro de fuso inválido, reenvio após outra alteração, sincronização e uma série com fim em São Paulo. Uma tarefa em edição recebeu 409 após a troca e manteve os valores visíveis. Os [testes com PostgreSQL](../migrations/fuso_test.go) cobriram também tratamento e adiamento abertos, dose assumida, reposição, concorrência e reenvio. A [fila](../migrations/avisos_test.go) preservou o lembrete.
- Em uma cópia descartável com relógio fixo em 01/11/2026 às 03h30 UTC, trocamos o fuso da Casa Verde com três cães por Configurações. Ana e João viram o passeio de João passar de 00h30 de 01/11 para 23h30 de 31/10. A agenda e o aviso acompanharam a troca. O total de novembro de R$ 15,20 deu lugar aos R$ 12,50 de outubro. Conferimos ambos os extratos e a Casa Azul permaneceu igual. A 320 × 680, o axe-core não indicou violações nas regras testadas em Configurações nos dois temas.
- Passaram os testes de [família](../tests/e2e/familia.cjs), [Configurações](../tests/e2e/configuracoes.cjs) e [instalação](../tests/e2e/instalacao.cjs) com atualização do cache, além de `sh deploy/check.sh` com PostgreSQL 17, detector de corridas, reinício e saúde 200, 503 e 200. Conferimos `go vet ./...`, formatação Go, sintaxe JavaScript, OpenAPI 0.12.0, links e `git diff --check`.
- A [execução 51891389699](https://github.com/edemuner/diaurio/actions/runs/51891389699) do GitHub Actions passou no commit `9772012` com `sh deploy/check.sh`. Os testes de navegador foram locais.

## B3 • Fuso da família na API

Em 25/12/2026, a partir de `0217917`, implementamos [D40](decisoes.md) em cerca de seis minutos de desenvolvimento e verificações locais. Sem migração de banco. Veja o [guia local](local.md#fuso-horário-da-família) e o [contrato HTTP](../api/openapi.yaml).

- `POST /familias` aceita só o nome. O servidor define `America/Sao_Paulo`. O formulário atual ainda envia esse valor e continua funcionando. Outros fusos na criação recebem 400. A retirada do campo e o ajuste pela interface ficam para B4.
- `POST /familias/fuso` exige administrador ativo, chave de reenvio, fuso anterior e novo fuso IANA. A [transação compartilhada](../internal/familia/operacoes.go) ordena as alterações com os agendamentos e registra a autoria. A agenda informa `fuso_original` para interpretar o fim de cada série.
- Os [testes de integração](../migrations/fuso_test.go) cobriram duas contas, três cães, uma família isolada, administrador inativo, virada de data entre Kiritimati e Pago Pago, reenvio simultâneo e tardio, conflito de edições e revisão única. A troca para Manaus preservou a série das 08h de São Paulo, a última data, a dose assumida e o aviso adiado. O [teste da fila](../migrations/avisos_test.go) preservou o identificador do lembrete após a troca.
- Passaram `sh deploy/check.sh` com PostgreSQL 17, detector de corridas, reinício e saúde 200, 503 e 200, `go vet ./...`, formatação Go, sintaxe JavaScript e validação do OpenAPI 0.11.0. No [Chrome](../tests/e2e/familia.cjs), a segunda conta exibiu Manaus e depois São Paulo sem recarregar a página. Passaram também agenda, doses, gastos, reconexão e exportação.
- Conferimos os links locais e `git diff --check`. No Docker Desktop, atualizamos só o contêiner da aplicação, com o mesmo binário dos testes. A saúde retornou 200 e a nova rota recusou o acesso sem sessão com 401. O contêiner do banco foi preservado.
- Em 26/12/2026, a [execução 51887348241](https://github.com/edemuner/diaurio/actions/runs/51887348241) do GitHub Actions passou no commit `5092885` com `sh deploy/check.sh`. A primeira tentativa parou antes dos testes porque o Docker Hub retornou 502 para a imagem do Go. A segunda passou com o mesmo código. O teste de navegador foi local.

## B2 • Política de fuso da família

Em 25/12/2026, a partir de `b40a174`, o solicitante aprovou [D39](decisoes.md#política-de-fuso-da-família). Novas famílias começarão em `America/Sao_Paulo`. Todos os membros ativos poderão consultar o fuso e só administradores ativos poderão alterá-lo. A troca afetará a exibição e os novos agendamentos. As séries existentes manterão o fuso original, dispensando B3a e B3b. Cerca de três minutos de análise, ensaio local e documentação. Sem alteração no aplicativo, na API ou no banco do projeto.

- Passou `go test -race -count=1 ./...` com PostgreSQL 17 descartável. Em seguida, em uma cópia temporária dos [testes de integração](../migrations/familia_test.go), simulamos a troca alterando apenas `familias.fuso` da Casa Verde no banco de teste. Usamos dois responsáveis, três cães e outra família isolada.
- Na resposta de [GET /hoje](../internal/web/home.go) das duas contas, apareceu a tarefa diária das 08h de São Paulo às 07h em Manaus e o aviso às 06h45. Uma nova tarefa das 08h em Manaus teve aviso às 07h45. A [reposição concorrente](../internal/agenda/tarefas.go) manteve a série original e os intervalos de 12 horas. Um aviso adiado manteve o instante. Uma dose assumida manteve a reserva e a versão. O reenvio simulado de um lembrete preservou o identificador.
- Passaram os links locais e `git diff --check`. O ensaio verificou o comportamento atual da agenda. Naquele ensaio, a autorização da troca e a atualização dos outros aparelhos ficaram para B3 e a interface para B4.

## B1 • Configurações

Em 20/12/2026, conforme [D33 e D38](decisoes.md), partimos de `a3e36b4` com desenvolvimento e teste de navegador em paralelo. Cerca de seis minutos até a conferência da versão local, incluindo compilação e testes. Sem alteração da API ou do banco.

- O botão **Configurações** fica no cabeçalho de Hoje, inclusive sem família. A [página](../internal/web/index.html) separa Instalação e Notificações. O [cliente](../internal/web/app.js) preserva os formulários de Hoje na navegação e consulta o estado dos avisos sem pedir permissão. A consulta poderá ser usada em C9. A mensagem fixa dos formulários de tarefa e tratamento continua em U04.
- O [teste de Configurações](../tests/e2e/configuracoes.cjs) passou a 320 × 680 nos dois temas, com foco, teclado, rascunho, retorno pelo botão e pelo navegador, instalação manual e simulada, permissão bloqueada, servidor sem VAPID, ativação e desativação simuladas e perda da sessão. Na revisão visual, ajustamos o cabeçalho para manter **Sair** na mesma linha a 320 pixels. O axe-core não apontou violações nas regras verificadas nos dois temas.
- O [teste da família](../tests/e2e/familia.cjs) passou após identificar o link DiÁUrio pelo papel acessível, pois o nome também aparece na explicação de instalação. Conferimos dois responsáveis, três cães, outra família isolada, autoria, reenvio, concorrência, sincronização, reconexão e exportação. Passaram [acesso](../tests/e2e/acesso.cjs) e [instalação da PWA](../tests/e2e/instalacao.cjs) com dois avisos simulados. O service worker removeu o cache de teste da versão 10 e guardou a nova página e o JavaScript na versão 11.
- Passaram a sintaxe JavaScript, `go vet ./...`, `sh deploy/check.sh` com PostgreSQL, detector de corridas, reinício e saúde 200, 503 e 200, os links locais e `git diff --check`. No Docker Desktop, atualizamos apenas o contêiner da aplicação e conferimos a saúde e os três arquivos servidos. Veja o [guia local](local.md#configurações). A entrega real de avisos nos celulares segue pendente.
- A [execução 50679983123](https://github.com/edemuner/diaurio/actions/runs/50679983123) do GitHub Actions passou no commit `d4f5638` em 20/12/2026 com `sh deploy/check.sh`. Os testes de navegador foram executados localmente.

## Bloco A • Ambiente e acesso

Em 18/12/2026, conforme [D37](decisoes.md), três agentes trabalharam a partir de `09dbc34` com integração e revisão conjuntas. Sem migração de banco. Veja o [guia local](local.md) e o [contrato HTTP](../api/openapi.yaml).

- **A1 (D28).** O [arquivo adicional do Compose](../deploy/compose.override.yaml) substituiu o encaminhador temporário. O banco publica somente `127.0.0.1:15432` em desenvolvimento. A configuração base não publica a porta. O driver JDBC do DBeaver, executado fora da interface gráfica, leu `app.caes` antes da troca, depois e após recriar os contêineres. A comparação confirmou o mesmo conteúdo, os volumes foram preservados e a saúde retornou 200.
- **A2 (D29) e A3 (D30).** Os formulários de acesso mostram apenas o erro atual. O [teste no Chrome](../tests/e2e/acesso.cjs) alterna a ordem das tentativas e confere foco, validação nativa, dados seguros e aviso de rede. O e-mail duplicado recebe 409 no campo correto com orientação para entrar ou usar outro endereço. Conforme D30, o cadastro revela que o endereço está em uso, sem dados adicionais da conta.
- **A4 (D30).** A [API](../internal/web/json.go) orienta conforme a operação, preservando a mesma resposta para recurso inexistente ou sem acesso. Os [testes de mensagens](../internal/web/json_test.go) distinguem credenciais, sessão, limites, indisponibilidade e conflitos de chave, refeição ou ocorrência. Se não puder confirmar uma gravação, confira o resultado antes de repetir.
- **A5 (D31).** [Conta e sessão](../internal/familia/contas.go) são criadas na mesma instrução SQL. O navegador abre Hoje ou mostra a família do convite até o aceite explícito. Recarregar preserva a prévia. Voltar às famílias ou sair dispensa a prévia.
- **A6 (D32).** Cadastro e redefinição aceitam de 8 a 50 pontos de código Unicode. O login mantém as senhas antigas. Os [testes HTTP](../internal/web/app_test.go) e de [integração](../migrations/familia_test.go) cobrem os limites de 7, 8, 50 e 51 com acentos e emojis e uma senha anterior de 256 emojis.

### Verificações de 18 e 19/12

- Passaram `go vet ./...`, formatação Go, sintaxe JavaScript, validação do OpenAPI, referências internas, links locais e `git diff --check`. O [script de integração](../deploy/check.sh) passou no Docker nativo com PostgreSQL, detector de corridas, reinício e saúde 200, 503 e 200. O Docker Desktop parou de responder durante compilações simultâneas. Após reiniciar o serviço e carregar a imagem testada, conferimos a página, o JavaScript, a saúde e os dados por JDBC novamente.
- No banco descartável, dois cadastros simultâneos com o mesmo e-mail resultaram em 200 e 409, com uma única sessão. O comando de redefinição aceitou 8 e 50 caracteres, recusou 7 e 51 e preservou o acesso após as recusas. Conferimos os motivos nos logs sem os e-mails de teste.
- No primeiro ensaio, o teste tentou reutilizar uma chave de pesagem antes de salvá-la. Na abertura offline, o Chrome também informou `navigator.onLine` verdadeiro. Ajustamos a ordem da pesagem e verificamos o aviso de falha de atualização, o bloqueio de escrita e a reconexão. Passaram os testes de [acesso](../tests/e2e/acesso.cjs), [família](../tests/e2e/familia.cjs) e [instalação](../tests/e2e/instalacao.cjs). Cobriram sessão e convite após recarga, saída, dois responsáveis, três cães, outra família isolada, autoria, reenvio, agenda, despesas, exportação e dois avisos simulados.
- A [execução 50478229193](https://github.com/edemuner/diaurio/actions/runs/50478229193) do GitHub Actions passou no commit `c2a8f5a` em 19/12/2026 com `sh deploy/check.sh`. O Chrome e o comando de redefinição foram verificados localmente. O serviço informou que executou `actions/checkout@v4` com Node.js 24 pela descontinuação do Node.js 20.
- Esforço observado de A1 a A3 até a primeira implementação e checagens individuais, aproximadamente 3 min, 2 min e 1 min, respectivamente. Houve sobreposição de trabalho. Integração, revisão e publicação foram compartilhadas pelo bloco. As medições parciais não bastam para recalibrar as sessões com migração.

## Próximos itens de desenvolvimento

**C8 (U03)** é a próxima sessão do [roteiro](execucao.md). Separar as doses previstas de **Novo tratamento** no cartão do cão. Conferir zero e várias doses, revisão atualizada e reserva de outro responsável.

### Tickets de usabilidade

Dos 15 tickets da [revisão de 18/12](usabilidade.md), U01 foi concluído em C1 e C2 e U02 em C3 a C7. Restam 13 tickets abertos.

| Tickets | Tipo | Total |
|---|---|---|
| [U03 a U06](usabilidade.md#prioridade-alta) | Melhoria de prioridade alta | 4 |
| [U07 a U13](usabilidade.md#prioridade-média) | Melhoria de prioridade média | 7 |
| [H01 e H02](usabilidade.md#validação-com-usuários) | Validação com usuários | 2 |

No Chrome com dados simulados, verificamos o primeiro acesso sem família, uma família sem cães e outra com três cães. Com três pendências em uma tela de 375 × 760, **Cadastrar cão** apareceu a 2.966 pixels do topo. A revisão também reproduziu perda de rascunho e de foco em tela de 360 × 740.

## Concluído

- [Requisitos do MVP e das próximas versões](requisitos.md) documentados.
- [Plano v1](plano.md) preparado com arquitetura, modelo de dados, fluxos, testes e nove etapas.
- [Decisões e propostas](decisoes.md) registradas, incluindo a autorização para o repositório público.
- [Instruções para novas sessões](../AGENTS.md) e [skill do projeto](../.agents/skills/diaurio/SKILL.md) disponíveis no Git local.
- [Repositório público no GitHub](https://github.com/edemuner/diaurio) criado em 15/12/2026. O primeiro `git push -u origin main` publicou a documentação até o commit `05854b6` e configurou o acompanhamento de `origin/main`.
- Plano v1 aprovado sem ressalvas em 15/12/2026, conforme [D09](decisoes.md).
- Encerramento de cada fase com commit, push e conferência do remoto definido em [D14](decisoes.md). Links locais e alterações desde a etapa 1 conferidos com verificação de caminhos e `git diff --check`.

## Etapa 1 • Fundação

- Servidor Go com pgx e PostgreSQL 17, migração inicial via Goose, logs JSON e [contrato HTTP](../api/openapi.yaml) para GET /healthz.
- [Guia local](local.md) e [verificação automatizada](../deploy/check.sh) configurada no [GitHub Actions](../.github/workflows/test.yml).
- Em 15/12/2026, passaram go vet, validação do Compose, leitura dos YAML, conferência dos links locais e inicialização em volume vazio. A imagem postgres:17-bookworm substituiu a variante Alpine após erro de execução local.
- Em 15/12/2026, `sh deploy/check.sh` terminou com código 0. O esquema app evitou a colisão com o nome do usuário do banco no reinício. A rota respondeu 200, 503 durante a pausa do banco e 200 após a retomada. O Docker local não religou o contêiner na tentativa com parada completa. O script usa pausa e retomada.
- Passaram os testes HTTP e de migração repetida com PostgreSQL real via `go test -race -count=1 ./...`.
- Em 15/12/2026, a fase 1 foi publicada na main com Conventional Commits. A [execução 49659840033](https://github.com/edemuner/diaurio/actions/runs/49659840033) passou no commit `a3e6ada` com o mesmo script de integração.

## Etapa 2 • Contas e família

- Iniciada em 15/12/2026 conforme [D12](decisoes.md). A [migração 002](../migrations/002_familia.sql) adiciona usuários, sessões, famílias, membros e convites. A página inicial permite criar conta, entrar, sair, criar grupo com fuso IANA e conferir um convite antes de aceitar.
- Senhas com Argon2id, sessões revogáveis de 30 dias e recuperação administrativa. Convites de administrador ativo expiram em 24 horas. Tokens de sessão e convite são armazenados em hash. Veja o [guia local](local.md) e o [contrato dos formulários](../api/openapi.yaml).
- Em 15/12/2026 passaram go vet, leitura do YAML e referências do contrato, links locais e git diff --check. Os [testes HTTP](../internal/web/app_test.go) e de [integração](../migrations/familia_test.go) com PostgreSQL e detector de corridas verificaram origem, limite de tentativas, duas contas no grupo, terceira conta isolada, autorização, expiração, reuso, aceite concorrente, saída e redefinição de senha.
- Em 15/12/2026, `sh deploy/check.sh` terminou com código 0. O [teste Playwright](../tests/e2e/familia.cjs) passou em três contextos isolados do Chrome a 375 × 760, incluindo cadastro após abrir o link, confirmação do grupo, visibilidade dos dois responsáveis e recusa de reuso por outra conta. A validação da etapa 2 no GitHub Actions permanece pendente.

## Etapa 3 • Cães e Hoje

- Em 15/12/2026, conforme [D13](decisoes.md), a [migração 003](../migrations/003_caes.sql) adicionou perfis e pesagens com autoria. A tela Hoje mostra os cães por família, idade pela data local, peso mais recente e estado vazio. Veja o [guia de execução e volumes](local.md) e o [contrato HTTP](../api/openapi.yaml).
- O [teste no Chrome](../tests/e2e/familia.cjs) passou a 375 × 760 com duas contas na mesma família e uma terceira isolada. Conferiu três cães com fotos sintéticas, cartões nos dois temas sem rolagem horizontal, bloqueio de foto e pesagem para a terceira conta, lançamento retroativo, dois envios simultâneos da mesma pesagem e conflito ao mudar o valor com a mesma chave.
- Em 15/12/2026, `sh deploy/check.sh` terminou com código 0. Passaram inicialização, reinício, pausa e retomada do PostgreSQL e `go test -race -count=1 ./...`, incluindo [idade, peso e foto inválida](../internal/caes/caes_test.go).
- Passaram go vet, leitura do OpenAPI, referências internas, links locais e git diff --check. A validação no GitHub Actions das etapas 2 e 3 segue pendente.
- Limitação operacional da etapa 3. Uma falha de gravação no banco após salvar a imagem pode deixar um arquivo privado sem vínculo. Ao revisar backups, conferir os vínculos antes de remover qualquer arquivo.

## Correção de cadastro

- O cadastro identifica nome, e-mail ou senha inválidos e preserva nome e e-mail sem devolver a senha. Passaram os testes Go com detector de corridas e PostgreSQL descartável. No app local, uma senha curta retornou HTTP 400 com orientação específica e a rota de saúde respondeu OK.

## Etapa 3.1 • Observabilidade básica

- Em 15/12/2026, conforme [D18](decisoes.md), implementamos o registro JSON de acesso e o cabeçalho X-Request-ID. Veja o [guia de diagnóstico](local.md) e o [contrato HTTP](../api/openapi.yaml). Sem migração de banco.
- No [Chrome](../tests/e2e/familia.cjs) com Compose descartável, os IDs das respostas coincidiram com os logs do cadastro. O 400 indicou senha curta (`senha_curta`) e o 200 recebeu outro ID após a correção. Passaram também os cenários com dois responsáveis, três cães, outra conta isolada e reenvio concorrente.
- Passaram go vet, `sh deploy/check.sh` com PostgreSQL e detector de corridas, [testes de privacidade dos logs](../internal/web/access_test.go), leitura do YAML e referências do OpenAPI, links locais e git diff --check. Em 18/12/2026, confirmamos que a [execução 49703221247](https://github.com/edemuner/diaurio/actions/runs/49703221247) do GitHub Actions passou no commit `6acd605`.

## Etapa 3.2 • Feedback visual e validação

- Em 16/12/2026, conforme [D16 e D19](decisoes.md), os [formulários HTML](../internal/web/index.html) passaram a distinguir erro, atenção, sucesso e informação por texto, ícone e cor. O primeiro campo inválido recebe foco, borda e descrição do erro. As falhas gerais aparecem junto à ação. Sem migração de banco.
- Na [versão 3.2](https://github.com/edemuner/diaurio/blob/9e7dfdb/internal/web/forms.go), o servidor restaurava campos seguros no formulário correspondente. Senhas e arquivos ficavam vazios. Após erro de validação no perfil ou na pesagem, a seção reabria e preservava a chave de reenvio. Veja o [roteiro local](local.md) e o [contrato HTTP](../api/openapi.yaml).
- O [teste no Chrome](../tests/e2e/familia.cjs) passou a 375 × 760 nos temas claro e escuro. Conferiu teclado, foco, descrição acessível e remoção do erro de senha, com o aviso e o botão visíveis. Na resposta HTTP 400 aberta no Chrome em tela virtual, a saída de fala do Orca incluiu o nome do campo e a orientação de tamanho mínimo vigente naquele teste. O menor contraste calculado entre texto e fundo dos quatro tipos de aviso foi de 7,15 para 1.
- Passaram também os cenários de senha incorreta, fuso inválido, foto inválida, peso zero, pesagem anterior ao nascimento, dois responsáveis, três cães, terceira conta isolada e reenvio concorrente.
- Passaram `go vet ./...`, `sh deploy/check.sh` com PostgreSQL e detector de corridas, [testes HTTP](../internal/web/app_test.go), leitura do OpenAPI e referências internas, links locais e `git diff --check`. A [execução 49712452725](https://github.com/edemuner/diaurio/actions/runs/49712452725) do GitHub Actions passou no commit `9e7dfdb` com o mesmo script de integração.

## Correção do tamanho da senha

- Em 16/12/2026, conforme [D20](decisoes.md), o cadastro e a redefinição passaram a exigir de 12 a 256 caracteres Unicode. Rótulo, avisos e [contrato HTTP](../api/openapi.yaml) refletem os limites. O login de contas existentes permanece inalterado. Sem migração.
- O [teste no Chrome](../tests/e2e/familia.cjs) confirmou o rótulo e a descrição acessível do erro com 11 letras acentuadas nos dois temas. Em ambiente descartável, o cadastro aceitou 12 letras acentuadas. O [comando de redefinição](local.md) rejeitou 257 caracteres sem trocar a senha anterior e aceitou 256 emojis, com entrada confirmada.
- Passaram `go vet ./...`, `go test -race -count=1 ./...` com PostgreSQL, a conferência do OpenAPI e dos links locais e `git diff --check`. O app local exibiu o novo rótulo e respondeu com sucesso em `/healthz`.

## Etapa 3.3 • JavaScript e API JSON

- Em 16/12/2026, conforme [D17 e D21](decisoes.md), o [cliente JavaScript](../internal/web/app.js) passou a enviar os formulários com fetch e a montar os cartões com os dados de [GET /hoje](../internal/web/home.go). O [servidor](../internal/web/app.go) mantém as rotas de escrita e a validação em Go. Os POST devolvem JSON, inclusive nos erros. Fotos usam envio multipart e leitura privada em JPEG.
- A interface requer JavaScript. O formato anterior de envio com `application/x-www-form-urlencoded` retorna 415. Não houve migração de banco. Veja o [contrato HTTP](../api/openapi.yaml) e o [guia de atualização e diagnóstico](local.md).
- O [Playwright](../tests/e2e/familia.cjs) conferiu o cadastro a 375 × 760 em tema claro e escuro. Os IDs das respostas 400 e 200 coincidiram com os logs nos dois temas. O erro indicou `senha_curta` e a correção removeu o aviso. A navegação por teclado, o foco e a descrição acessível foram preservados.
- O teste acompanhou dois responsáveis, três cães com fotos sintéticas e uma terceira conta isolada. Simulou perda de resposta após a gravação do peso e falha de leitura de Hoje após confirmação. O primeiro caso preservou a chave de reenvio e o segundo repetiu apenas a consulta. Os três contextos concluíram os fluxos sem recarregar o documento. A terceira conta cadastrou um cão sem foto na própria família e voltou à entrada quando perdeu a sessão.
- Os [testes de integração](../migrations/familia_test.go) verificaram aceite concorrente de convite, autoria dos registros, data local, isolamento, uma única pesagem após envios simultâneos e conflito com outra autoria.
- Passaram `go vet ./...`, os [testes HTTP](../internal/web/app_test.go) e a integração com PostgreSQL e detector de corridas em `sh deploy/check.sh`. O teste de saúde obteve 200, 503 e 200 ao pausar e retomar o banco. Conferimos o OpenAPI, amostras de respostas 200, 400, 401, 403 e 415, os links locais e `git diff --check`.
- A [execução 49788580921](https://github.com/edemuner/diaurio/actions/runs/49788580921) do GitHub Actions passou no commit `b6588ed` com o mesmo script de integração.

## Etapa 4 • Rotina e histórico

- Em 16/12/2026, conforme [D22](decisoes.md), a [migração 004](../migrations/004_rotina.sql) adicionou operações e atividades. Hoje exibe a última refeição e o último passeio por cão, com hora local e autoria. O cartão abre o histórico em páginas de 20 registros. Veja o [guia de atualização e demonstração](local.md) e o [contrato HTTP](../api/openapi.yaml).
- O [Playwright](../tests/e2e/familia.cjs) passou no Chrome a 375 × 760. Ana registrou três porções diferentes e reenviou após perder a resposta. João viu a autoria no segundo contexto e registrou um passeio individual. Conferimos as notas, a seleção parcial para passeio em grupo, o bloqueio de outra família e o aviso de refeição recente nos dois temas. Uma nova refeição durante a revisão exigiu nova confirmação.
- Os [testes com PostgreSQL](../migrations/rotina_test.go) confirmaram o reenvio simultâneo, o conflito ao alterar dados da mesma chave, a disputa entre dois responsáveis, a janela de 30 minutos, a paginação e a recusa de leitura após desativar o membro. Uma falha induzida na segunda inserção desfez a primeira e liberou a chave.
- Passaram os [testes de validação](../internal/rotina/rotina_test.go), `go vet ./...`, `sh deploy/check.sh` com detector de corridas e saúde 200, 503 e 200, os links locais e `git diff --check`. Conferimos o OpenAPI e respostas 200, 400, 401, 404 e 409. Com uma conta em duas famílias, o mesmo teste exibiu 17/12 em Pacific/Kiritimati e 16/12 em Pacific/Pago_Pago. O servidor recusou um lote misturando cães das duas famílias.
- O instante é o da gravação no servidor. O registro não comprova a realização física do cuidado. No outro aparelho, toque em **DiÁUrio** para atualizar Hoje ou abra **Histórico**. Sincronização automática e avisos seguem na etapa 7.
- A [execução 49801021991](https://github.com/edemuner/diaurio/actions/runs/49801021991) do GitHub Actions passou no commit `f0ec5c2` com o mesmo script de integração.

## Etapa 5 • Agenda

- Em 16/12/2026, conforme [D23](decisoes.md), a [migração 005](../migrations/005_agenda.sql) acrescentou tarefas e ocorrências por cão. Hoje mostra atrasos, pendências, próximas ocorrências e conclusões do dia. Veja o [guia de atualização e demonstração](local.md) e o [contrato HTTP](../api/openapi.yaml).
- Os [testes com PostgreSQL](../migrations/agenda_test.go) verificaram atribuição, isolamento de outra família, reenvio, conflito de chave, adiamento de uma única ocorrência, disputa de conclusão entre dois responsáveis, histórico, virada da data local e reposição concorrente. Os [testes de recorrência](../internal/agenda/tarefas_test.go) cobrem intervalos, horários fixos, virada de ano e horário de verão.
- No Compose descartável, retrocedemos o ponto de reposição de quatro tarefas e reiniciamos o servidor. As 56 ocorrências mantiveram os mesmos identificadores, horários, avisos e vínculos de conclusão. Nas famílias Pacific/Kiritimati e Pacific/Pago_Pago, a tarefa das 00h15 ficou em dias locais distintos. O aviso das 23h45 ficou na véspera em cada fuso.
- O [Playwright](../tests/e2e/familia.cjs) verificou a agenda com três cães e dois responsáveis em contextos distintos do Chrome a 375 × 760. Ana atribuiu uma tarefa diária a João e adiou o aviso. João confirmou a conclusão. O segundo envio mostrou a autoria e apenas um registro apareceu no histórico de Mel.
- Passaram `go vet ./...`, `sh deploy/check.sh` com PostgreSQL e detector de corridas, a validação do OpenAPI, os links locais e `git diff --check`. A saúde retornou 200, 503 e 200. Conferimos respostas 200, 400, 401, 404 e 409 da agenda. A aplicação e a reversão da migração 005 em um banco de teste sem conclusões preservaram uma refeição avulsa da etapa 4.
- As tarefas registram o que os responsáveis informam. Para atualizar outro aparelho, toque em **DiÁUrio**. O horário do aviso fica salvo. Notificações e sincronização automática entram na etapa 7.
- A [execução 49833024664](https://github.com/edemuner/diaurio/actions/runs/49833024664) do GitHub Actions passou no commit `82972ff` com o mesmo script de integração.

## Etapa 6 • Medicamentos

- Em 16/12/2026, conforme [D24](decisoes.md), a [migração 006](../migrations/006_medicamentos.sql) vinculou os tratamentos por cão à agenda. A revisão consulta a última administração do mesmo medicamento. O cartão mostra a última dose registrada para o cão. Veja o [guia de atualização e demonstração](local.md) e o [contrato HTTP](../api/openapi.yaml).
- No [Playwright](../tests/e2e/familia.cjs), com três cães e dois responsáveis em contextos distintos do Chrome a 375 × 760, conferimos o erro para dose zero e a revisão nos dois temas. Ao disputar a mesma dose, uma conta recebeu 200 e a outra recebeu 409 com o nome de quem assumiu. A terceira conta, de outra família, recebeu 404. Simulamos perda da resposta após confirmar. O reenvio recuperou a mesma operação e o histórico exibiu uma única administração.
- No Compose descartável, uma dose assumida e duas administrações conservaram os vínculos após reinício. Em Pacific/Kiritimati e Pacific/Pago_Pago, o aviso das 23h45 ficou na véspera de cada dose das 00h15. A reversão da migração foi bloqueada com tratamentos. Sem tratamentos, a reversão e a reaplicação preservaram refeições, passeios e conclusão de tarefa.
- Os [testes com PostgreSQL](../migrations/medicamentos_test.go) cobriram o fim inclusivo, a liberação explícita, o reenvio de uma ação antiga, o bloqueio da conclusão como tarefa comum, duas confirmações concorrentes e a revisão do próximo horário. Os [testes de validação](../internal/saude/tratamentos_test.go) cobriram precisão, formato e unidade.
- Nas primeiras execuções simultâneas do Compose, o banco demorou a inicializar e excedeu o prazo de saúde. Na repetição isolada, `sh deploy/check.sh` passou com PostgreSQL, detector de corridas e saúde 200, 503 e 200.
- Passaram `go vet ./...`, a validação do OpenAPI, os links locais, `git diff --check` e a conferência de respostas 200, 400, 401, 404 e 409. Os logs de acesso não continham os nomes fictícios dos medicamentos, o valor da dose nem as notas.
- Apenas quem assumiu pode confirmar ou liberar. Uma interrupção mantém a reserva. O sistema protege o registro por ocorrência. Não comprova o cuidado físico nem reúne tratamentos cadastrados em duplicidade. Por enquanto, toque em **DiÁUrio** no outro aparelho para atualizar Hoje.
- A [execução 49932417281](https://github.com/edemuner/diaurio/actions/runs/49932417281) do GitHub Actions passou no commit `a789c46` com o mesmo script de integração.

## Etapa 7 • PWA e avisos

- Em 16/12/2026, conforme [D25](decisoes.md), a [migração 007](../migrations/007_avisos.sql) acrescentou as revisões usadas por SSE, as assinaturas de sessão e a fila de Web Push. Veja o [guia de instalação, configuração e teste](local.md) e o [contrato HTTP](../api/openapi.yaml).
- No [teste de instalação](../tests/e2e/instalacao.cjs), o Chrome em perfil temporário instalou e removeu a PWA. O navegador simulou a chegada de um lembrete e de uma conclusão. O service worker mostrou textos genéricos sem identificadores familiares.
- O [teste de família](../tests/e2e/familia.cjs) passou a 375 × 760 com três cães, dois responsáveis e uma terceira conta isolada. A refeição, o adiamento e a administração apareceram no outro aparelho sem recarregar a página. Com avisos bloqueados, a agenda permaneceu disponível. Sem rede, o envio ficou bloqueado. A reconexão preservou o rascunho e mostrou a mudança remota após fechar o formulário. O cache continha apenas os cinco recursos estáticos.
- Em uma consulta sem EventSource, Hoje mostrou a nova família em 30 segundos e exibiu 17/12 em Pacific/Kiritimati quando ainda era 16/12 em São Paulo. O fluxo SSE devolveu apenas `atualizar` com sessão válida e HTTP 401 antes da entrada e após a saída.
- Durante o teste de abertura offline, uma aba do Chrome não recebeu o evento de reconexão. Acrescentamos a verificação em quatro segundos enquanto a interface indica desconexão. Na repetição, a nova aba abriu sem dados privados e mostrou a agenda após a rede voltar.
- Os [testes com PostgreSQL](../migrations/avisos_test.go) verificaram antecedência, atribuição, reenvio, destinatários, expiração da assinatura pelo provedor, conclusão única e cancelamento após adiamento, conclusão ou perda de acesso. O [teste do remetente](../internal/avisos/push_test.go) conferiu criptografia, VAPID e restrição de endpoints com transporte simulado.
- Em um banco descartável, executamos a reversão e a reaplicação da migração 007 dentro de uma transação de teste. As 40 atividades permaneceram no banco e a agenda ficou com 23 ocorrências. Reverter remove assinaturas e avisos.
- Passaram `go vet ./...`, `sh deploy/check.sh` com detector de corridas, reinício e saúde 200, 503 e 200, validação do OpenAPI, referências, links locais e `git diff --check`.
- A [execução 49940148043](https://github.com/edemuner/diaurio/actions/runs/49940148043) do GitHub Actions passou no commit `5f5237a`. O serviço avisou que executou `actions/checkout@v4` com Node.js 24 porque o Node.js 20 foi descontinuado.

## Pendência da etapa 7

Instalar nos dois celulares da família por HTTPS e validar a entrega real pelo provedor com VAPID, incluindo o lembrete antecipado e o aviso de conclusão. Repetir a recusa da permissão, a consulta de pendências e a reconexão nos aparelhos. A entrega pode falhar ou atrasar. Confira Hoje antes de agir. O registro não comprova que o cuidado aconteceu.

## Etapa 8 • Despesas

- Em 16/12/2026, conforme [D26](decisoes.md), a [migração 008](../migrations/008_despesas.sql) adicionou as compras e as cotas por cão. Hoje mostra o total do mês local da família. **Ver gastos** permite consultar o mês escolhido, o pagador, a autoria e o rateio. Veja o [guia de atualização e demonstração](local.md) e o [contrato HTTP](../api/openapi.yaml).
- No [Playwright](../tests/e2e/familia.cjs), a 375 × 760 nos temas claro e escuro, Ana registrou R$ 90,02 de ração pagos por João para três cães. Após perder a resposta, o reenvio recuperou a mesma operação. A tela de João atualizou automaticamente. O extrato mostrou uma compra com cotas de R$ 30,01, R$ 30,01 e R$ 30,00. Os R$ 3,50 de Mel em 31/12/2023 apareceram apenas no mês escolhido. A terceira conta não teve acesso. Passaram também instalação e avisos simulados no Chrome.
- Os [testes de valores e datas](../internal/despesas/despesas_test.go) e a [integração com PostgreSQL](../migrations/despesas_test.go) conferiram precisão, sobra de centavos, seleção repetida, duas ordens de envio simultâneas, conflito de chave, recusa de pagador externo e reversão do pedido misto. Às 00h30 UTC de 01/01/2024, a consulta em UTC incluiu os dois lançamentos de janeiro e em UTC−3 incluiu apenas o de dezembro.
- Em duas famílias da mesma conta, a compra de 17/12 foi recusada onde ainda era 16/12. O servidor rejeitou uma compra com cães dos dois grupos. Conferimos respostas 200, 400, 401, 403, 404, 409 e 415 contra o OpenAPI. Os logs de acesso omitiram valores, categorias e parâmetros da consulta.
- No Compose descartável, a reversão e a reaplicação da migração passaram em uma transação sem despesas. Com compras, a reversão foi bloqueada. Após recriar o contêiner da aplicação, todas as somas dos rateios coincidiram com os valores gravados.
- Passaram `go vet ./...`, `go test -race -count=1 ./...` com PostgreSQL, a validação do OpenAPI e das referências, os links locais e `git diff --check`. O `sh deploy/check.sh` terminou com código 0 e verificou reinício, pausa do banco e recuperação com respostas 200, 503 e 200.
- A [execução 49944239228](https://github.com/edemuner/diaurio/actions/runs/49944239228) do GitHub Actions passou no commit `ceec155` com o mesmo script de integração.

## Etapa 9 • Piloto familiar

- Em 17/12/2026, conforme [D27](decisoes.md), implementamos [exportação por família](../internal/exportacao/exportacao.go), [backup criptografado](../deploy/backup.sh) e [restauração isolada](../deploy/restaurar.sh). Sem migração nova. Veja o [guia do piloto](piloto.md) e o [contrato HTTP](../api/openapi.yaml).
- No [Chrome](../tests/e2e/familia.cjs), Ana e João acompanharam três cães, registraram pesagens, refeições, passeios, tarefa, uma administração fictícia e duas despesas. A terceira conta, de outra família, recebeu 404. O reenvio após perda de resposta preservou os registros. Os dois responsáveis baixaram o mesmo conteúdo.
- A primeira auditoria no Chrome a 320 × 680 identificou que a barra fixa deixava apenas 11,4 pixels de altura disponíveis em um botão de conclusão. A barra agora fica no fim de cada família, com atalho pelo topo. Na repetição, o axe-core não apontou violações nas regras executadas em Hoje, na revisão de dose e no cadastro com erro, nos temas claro e escuro. Conferimos foco, teclado, descrição do erro e largura da página.
- Em projetos Compose descartáveis, copiamos o PostgreSQL e as fotos com a aplicação parada e ciframos o pacote com GPG. A recuperação em volumes novos conferiu os hashes das fotos. Após nova entrada, a [comparação](../tests/e2e/comparar.py) confirmou ZIPs idênticos byte a byte, com 12 pares JSON e CSV, quatro pesagens, dez atividades, fotos, autoria e somas dos rateios. Um arquivo truncado e a tentativa de restaurar sobre um projeto existente foram recusados.
- Com a mesma conta em duas famílias, a data era 17/12 em São Paulo e 18/12 em Pacific/Kiritimati. A criação da segunda família e de um cão nesse grupo não alterou o ZIP da primeira. A família vazia exportou listas vazias e cabeçalhos CSV. Conferimos a proteção de texto iniciado por sinal de fórmula e a ausência de parâmetros nos logs.
- Na instalação restaurada, simulamos foto ausente e arquivo com conteúdo alterado. A exportação retornou 503 nos dois casos e voltou a entregar o ZIP original com 200 após repor o JPEG correto.
- No primeiro teste de integração, a comparação tentou usar um membro desativado pelo cenário de avisos. A comparação passou para antes dessa desativação e o teste de acesso após a perda do vínculo exige 404.
- Em 17/12/2026, o [ensaio automatizado](../tests/e2e/piloto.sh) terminou com código 0, incluindo instalação da PWA, dois avisos simulados, verificação de sessões encerradas e repetição da restauração com comparação de ZIPs. O [teste de integração da exportação](../migrations/exportacao_test.go) e a suíte com PostgreSQL e detector de corridas passaram em `sh deploy/check.sh`, com reinício e respostas de saúde 200, 503 e 200.
- Passaram também `go vet ./...`, formatação dos arquivos Go, sintaxe dos scripts e do JavaScript, configuração do Compose, validação do OpenAPI e referências, links locais e `git diff --check`.
- A [execução 50108885740](https://github.com/edemuner/diaurio/actions/runs/50108885740) do GitHub Actions passou no commit `5fad737` com `sh deploy/check.sh`. O ensaio com Chrome e GPG foi executado localmente.

## Antes do uso real

1. Concluir a [demonstração nos dois celulares](local.md#demonstração-nos-dois-celulares) com HTTPS e VAPID. Repetir a navegação com leitor de tela e fonte ampliada. O Chrome simulou as notificações. Falta confirmar a entrega pelo provedor.
2. Configurar a chave pública e o destino externo do servidor, programar o [backup diário](piloto.md#backup-diário) e verificar uma recuperação a partir desse destino. O ensaio usou um diretório local temporário. A retenção de 30 dias aguarda decisão.
3. Registrar o resultado de [um dia com dois responsáveis](piloto.md#um-dia-com-dois-responsáveis). Conferir pendências e autoria com os dois responsáveis. O aplicativo registra informações e não comprova que o cuidado aconteceu. A evolução após o MVP segue fora desta etapa.
