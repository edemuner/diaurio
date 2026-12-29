# Registro de decisões • 15/12/2026

**Estado do plano v1 — aprovado em 15/12/2026.** Etapa 1 iniciada conforme D10. Documentação inicial publicada no [GitHub](https://github.com/edemuner/diaurio) conforme D08.

## Definido pelo solicitante

D01. Go, PWA mobile-first e monólito modular. Manter coesão por domínio e implantação simples. O MVP e os requisitos completos estão em [requisitos](requisitos.md).

D08. Em 15/12/2026, o solicitante autorizou a criação do repositório público diaurio no GitHub, substituindo a proposta de repositório privado. Manter credenciais, dados familiares, fotos e backups fora do Git. Naquele momento, a aprovação do plano ainda estava pendente.

D09. Em 15/12/2026, o solicitante aprovou o [plano v1](plano.md) sem ressalvas, incluindo as nove etapas do MVP e as decisões D02 a D07. A evolução posterior permanece fora do MVP. A etapa 1 começará em um novo chat.

D10. Em 15/12/2026, o solicitante pediu o início da etapa 1 (Fundação), sem ressalvas adicionais. Mantém-se D09. Esta entrega cobre inicialização, banco, migrações, saúde, logs, contrato, testes e guia local. Contas e dados familiares entram nas etapas seguintes.

D11. Em 15/12/2026, o solicitante definiu Conventional Commits para os próximos commits do projeto. A convenção facilita a leitura do histórico por tipo de alteração. Os commits anteriores permanecem intactos. Veja os exemplos em [AGENTS.md](../AGENTS.md).

D12. Em 15/12/2026, o solicitante pediu o início da etapa 2, contas e família, sem ressalvas adicionais. Mantêm-se D04 e D09. A demonstração cobre duas contas no mesmo grupo, convites temporários de uso único e isolamento de outra família.

D13. Em 15/12/2026, o solicitante pediu o início da etapa 3, Cães e Hoje, sem ressalvas adicionais. Mantêm-se D07 e D09. A demonstração inclui três perfis, fotos privadas, pesagens e cartões nos dois temas.

D14. Em 15/12/2026, o solicitante definiu commit e push ao fim de cada fase para evitar que entregas prontas fiquem apenas no repositório local aguardando um pedido de publicação. A regra complementa D11 e mantém as restrições de D08. Veja [AGENTS.md](../AGENTS.md).

D15. Em 15/12/2026, o solicitante priorizou a observabilidade básica para testes locais antes da etapa 4. O cadastro retornou 400 sem registrar qual validação falhou. Usaremos os logs JSON existentes e o Docker Compose, sem infraestrutura adicional. A preferência por uma mensagem curta fica registrada. Na ocasião, o formato da resposta ficou em aberto. D17 registra a escolha posterior.

D16. Em 15/12/2026, o solicitante aprovou a etapa 3.2 do [plano](plano.md). O erro do cadastro aparecia distante da interação e sem destaque. Padronizar o retorno visual dos formulários antes da migração, com mensagens junto aos campos, foco e contraste nos dois temas.

D17. Em 15/12/2026, o solicitante aprovou a etapa 3.3 e substituiu a escolha de HTMX em D02 por JavaScript e API JSON. Fazer a migração antes de ampliar os fluxos reduz o volume de telas a adaptar. Respostas estruturadas facilitam a inspeção e o reaproveitamento da API. Em troca, o cliente assume a atualização da interface e o tratamento de falhas de rede. A alternativa de manter os dois formatos para cada formulário exigiria testar e manter ambos. Permanecem Go, o monólito, a validação no servidor e o HTML inicial. Início registrado em D21.

D18. Em 15/12/2026, o solicitante pediu a implementação da etapa 3.1 conforme D15, sem ressalvas adicionais. As etapas 3.2 e 3.3 ficam para entregas posteriores.

D19. Em 15/12/2026, o solicitante pediu a implementação da etapa 3.2 conforme D16, sem ressalvas adicionais. A entrega cobre os formulários atuais em HTML. A migração para a API JSON permanece na etapa 3.3.

D20. Em 16/12/2026, o solicitante pediu que o tamanho da senha fosse informado em caracteres. No cadastro e na redefinição, a faixa de 12 a 256 passa a contar pontos de código Unicode. Alterar apenas o texto manteria a divergência para letras acentuadas e emojis. A regra substitui a contagem em bytes para senhas novas. O login continua aceitando senhas anteriores e D04 permanece em vigor.

D21. Em 16/12/2026, o solicitante pediu o início da etapa 3.3 conforme D17, sem ressalvas adicionais. O escopo inclui os fluxos de contas, famílias, convites, Hoje, perfis, fotos e pesagens, com os avisos da etapa 3.2 e a correlação de logs da etapa 3.1.

D22. Em 16/12/2026, o solicitante pediu o início da etapa 4, Rotina e histórico, sem ressalvas adicionais. Conforme D09 e D17, a entrega cobre refeições e passeios avulsos, seleção de um ou vários cães, porções individuais, notas, autoria, histórico, alerta de refeição recente e reenvio seguro. Agenda, medicamentos e avisos automáticos seguem nas etapas 5 a 7.

D23. Em 16/12/2026, o solicitante pediu a implementação da etapa 5, Agenda, sem ressalvas adicionais. Conforme D09 e D17, a entrega inclui tarefas únicas e recorrentes por cão, atribuição, antecedência, adiamento, conclusão e histórico, com reposição após reinício e verificação da data local. Tratamentos e envio de avisos seguem nas etapas 6 e 7.

D24. Em 16/12/2026, o solicitante pediu o início da próxima fase, a etapa 6, Medicamentos, sem ressalvas adicionais. Conforme D09 e D17, a entrega cobre tratamentos por cão, horários com término, revisão da última administração, disputa pela dose, reconciliação explícita e histórico. A sincronização automática e o envio de avisos seguem na etapa 7.

D25. Em 16/12/2026, o solicitante pediu o início da etapa 7, PWA e avisos, sem ressalvas adicionais. Conforme D05, D06 e D09, a entrega inclui instalação, atualização automática de Hoje, bloqueio de escrita offline, reconexão, lembretes e avisos de conclusão. A validação em celulares reais permanece necessária antes do piloto.

D26. Em 16/12/2026, o solicitante pediu o início da etapa 8, Despesas, sem ressalvas adicionais. Conforme D09 e D17, a entrega cobre lançamentos individuais e compartilhados, data local, categoria, pagador, rateio e total mensal em Hoje. Relatórios e recorrência seguem para a evolução do MVP.

D27. Em 17/12/2026, o solicitante confirmou a execução da etapa 9, Piloto familiar, conforme D07 e D09. O escopo inclui exportação por família, backup diário criptografado, restauração isolada com comparação de dados e anexos, acessibilidade e ensaio de um dia com dois responsáveis e três cães. A demonstração nos celulares da etapa 7 continua necessária para o piloto real.

D28. Em 18/12/2026, o solicitante aprovou como próximo item de desenvolvimento o acesso ao PostgreSQL pelo DBeaver enquanto o ambiente local estiver em execução. Para dispensar a renovação do encaminhamento temporário, usaremos um arquivo `deploy/compose.override.yaml` local que publicará a porta 5432 do banco em `127.0.0.1:15432`. A configuração base e a de produção continuarão sem publicar a porta do banco. Mantêm-se a autenticação atual e a decisão D07.

D29. Em 18/12/2026, o solicitante pediu que a tela mostre um erro de tentativa por vez. Ao tentar entrar ou criar uma conta, remover o erro da tentativa anterior, inclusive quando veio do outro formulário. A mudança complementa D16 e D19.

D30. Em 18/12/2026, o solicitante pediu que as mensagens expliquem o que aconteceu sempre que o sistema conhecer a causa. Começar pelo cadastro com e-mail já usado e indicar como prosseguir. A mensagem explícita permite a quem tenta se cadastrar saber que o endereço já tem conta. Preservar a privacidade dos demais dados da conta.

D31. Em 18/12/2026, o solicitante pediu que o cadastro bem-sucedido inicie a sessão automaticamente para evitar a repetição das credenciais. A entrada automática substitui a etapa manual de login após criar a conta. O aceite de convites continua explícito.

D32. Em 18/12/2026, o solicitante definiu o intervalo de 8 a 50 caracteres, inclusive, para senhas novas. Esta decisão substitui apenas os limites de 12 a 256 de D20. Mantêm-se a contagem por pontos de código Unicode, a mesma regra para cadastro e redefinição e a validade das senhas existentes para entrar.

D33. Em 18/12/2026, o solicitante pediu uma página de Configurações com botão de acesso. A seção de instalação e avisos no topo de Hoje confundiu o uso. Separar a instalação do aplicativo das notificações e explicar a finalidade de cada opção.

D34. Em 18/12/2026, o solicitante pediu que o fuso horário saia do formulário Nova família e passe para Configurações. O fuso é compartilhado pela família e afeta a agenda. A regra para horários já agendados ficou em aberto até D39.

D35. Em 18/12/2026, o solicitante pediu uma tarefa para tornar o cadastro de cão fácil de encontrar, inclusive no primeiro acesso. Hoje é preciso ser membro ativo de uma família, que pode ter um único responsável. O pedido não definiu uma mudança no vínculo entre cães e famílias.

D36. Em 18/12/2026, o solicitante pediu que todas as observações da [revisão de usabilidade](usabilidade.md) entrassem na fila. U01 a U13 são melhorias. H01 e H02 são testes com usuários para orientar decisões sobre seleção em grupo e conteúdo do histórico. U11 trata da identificação da conta ao aceitar o link de convite. A entrada na família continua pelo link, conforme D04.

D37. Em 18/12/2026, o solicitante autorizou a execução do bloco A do [roteiro](execucao.md) com agentes e paralelismo a critério da coordenação. O escopo cobre A1 a A6 (D28 a D32), sem ressalvas adicionais. As decisões em aberto dos demais blocos continuam pendentes.

D38. Em 20/12/2026, o solicitante pediu a implementação do próximo passo de melhorias e permitiu o uso de agentes em paralelo. A sessão B1 do [roteiro](execucao.md) executa D33, com acesso a Configurações em Hoje, retorno e opções distintas para instalação e notificações. A política de fuso de D34 ficou para B2 (D39).

D39. Em 25/12/2026, o solicitante aprovou a [política de fuso da família](#política-de-fuso-da-família) em B2. A decisão completa D34 e substitui a sugestão de fuso no cadastro por um valor inicial definido pelo servidor. A implementação segue em B3 e B4 do [roteiro](execucao.md).

D40. Em 25/12/2026, o solicitante pediu a implementação do próximo passo, B3 do [roteiro](execucao.md), sem ressalvas adicionais. Aplicar D34 e D39 no servidor e na API, com criação pelo nome, controle de acesso à mudança de fuso e sincronização da família. A mudança de interface continua em B4.

D41. Em 26/12/2026, o solicitante autorizou B4 e B5 do [roteiro](execucao.md), com um agente por etapa e sem ressalvas adicionais. B4 aplica D34 e D39 na interface de Configurações e na agenda. B5 executa D35 no primeiro acesso e em Hoje, mantendo o vínculo do cão com a família e o aceite explícito de convites.

D42. Em 26/12/2026, o solicitante pediu a implementação de C1 do [roteiro](execucao.md), sem ressalvas adicionais. Preservar o cadastro de cão em edição ao registrar um passeio e ao receber atualizações de Hoje. Proteger os dados ao perder a sessão ou trocar de conta. A confirmação de descarte das janelas continua em C2, segunda parte de [U01](usabilidade.md#prioridade-alta).

D43. Em 27/12/2026, o solicitante pediu a implementação de C2 do [roteiro](execucao.md), sem ressalvas adicionais. Concluir [U01](usabilidade.md#prioridade-alta) com confirmação antes de descartar alterações ao fechar uma janela pelo botão ou por Esc. Permitir cancelar o descarte, manter a retomada do cadastro de cão de D42 e fechar sem confirmação após o sucesso.

D44. Em 27/12/2026, o solicitante pediu a execução de C3 do [roteiro](execucao.md) para definir as regras de encerramento de séries de [U02](usabilidade.md#prioridade-alta). A proposta foi aprovada em D45.

D45. Em 27/12/2026, o solicitante aprovou sem ressalvas as quatro [regras de encerramento de séries](#encerramento-de-séries) de C3. A decisão complementa D36 e preserva a política de fuso de D39. A implementação no produto fica para C4 a C7.

D46. Em 27/12/2026, o solicitante autorizou implementar C4 do [roteiro](execucao.md) conforme D45. O escopo inclui a migração, o serviço interno da agenda e os testes de encerramento e reposição. O tratamento dos horários já gerados, a fila de avisos e o acesso por HTTP e pela interface ficam para C5 a C7.

D47. Em 29/12/2026, o solicitante autorizou implementar C5 do [roteiro](execucao.md) conforme D45, sem ressalvas adicionais. Aplicar o corte aos horários já gerados na consulta e nas ações de tarefas e doses. Verificar atrasos, histórico, reenvios e disputas com reserva e confirmação. A fila de avisos fica para C6 e a operação de encerramento por HTTP e na interface para C7.

D48. Em 29/12/2026, o solicitante autorizou implementar C6 do [roteiro](execucao.md) conforme D45, sem ressalvas adicionais. Verificar o encerramento ao enfileirar lembretes e antes de cada envio, inclusive nas novas tentativas. Testar o cancelamento de lembretes já na fila e adiados, preservando os avisos de conclusão e os lembretes de outras séries. A rota e a interface de encerramento ficam para C7.

D49. Em 29/12/2026, o solicitante autorizou implementar C7 do [roteiro](execucao.md) conforme D45, sem ressalvas adicionais. Expor o encerramento por HTTP e pedir confirmação na interface para tarefas e tratamentos recorrentes. Verificar cancelamento, conflito, resolução de reserva e histórico após reinício com dois aparelhos simulados.

## Encerramento de séries

**Regras aprovadas em C3 (D45).** Uma série reúne as repetições de uma tarefa ou de um tratamento. Cada horário previsto é uma ocorrência. Concluir uma ocorrência registra aquele cuidado. Encerrar a série interrompe as repetições futuras e preserva o histórico.

Encerrar uma série de cada vez. Incluir repetições diárias, semanais e por intervalo, com ou sem data final. Excluir tarefas e tratamentos de ocorrência única. Usar o identificador da série para distinguir cadastros com o mesmo nome. Antes de confirmar, mostrar família, cão, tarefa ou medicamento, frequência e efeito sobre as pendências. Cancelar deixa tudo como estava.

| Decisão | Regra aprovada | Motivo e consequência |
|---|---|---|
| Quem encerra | Quem criou a série ou um administrador da família, com vínculo ativo. | A pessoa que cadastrou pode interromper a repetição e a administração pode agir se ela sair. A atribuição de um cuidado por si só não dá esse poder. |
| Quando cortar | Usar o instante do servidor ao aceitar o encerramento, após obter os bloqueios. Suspender as pendências com horário previsto igual ou posterior ao corte. | Evita depender do relógio do celular ou esperar até amanhã. Comparar instantes em UTC, independentemente do fuso exibido, da antecedência ou de um adiamento. Preservar o último dia original de D39. |
| Pendências anteriores | Manter em Hoje, identificadas como parte de uma série encerrada. Permitir registrar a conclusão, inclusive pelo fluxo de revisão e reserva de dose. Desativar lembretes e adiamentos. | Preserva os atrasos do [plano](plano.md#2-experiência-e-fluxos). Se ninguém registrar a conclusão, a pendência continuará visível. |
| Dose assumida | Bloquear o encerramento inteiro enquanto houver qualquer reserva na série, inclusive antes do corte. Mostrar quem assumiu e qual horário precisa de revisão. | Só quem assumiu pode confirmar o registro após o cuidado ou liberar a reserva. Se perder o acesso, será preciso recuperá-lo. Após resolver todas as reservas, pedir nova confirmação do encerramento. |

Por exemplo, Ana encerra a série de Mel às 14h de São Paulo. A pendência das 08h continua visível e o lembrete que João adiou para as 15h fica cancelado. Pendências das 14h em diante saem da agenda. Se João já registrou a conclusão da tarefa prevista para as 16h, o histórico conserva o nome dele e o horário do registro. As séries de Lua e Bento e as de outra família seguem iguais.

**Alternativas.** Permitir que qualquer responsável encerre amplia o efeito de um engano para todos os próximos horários. Restringir a ação à administração impede o próprio autor de corrigir uma repetição indevida. Retirar os atrasos da agenda pode ocultar cuidados ainda em aberto. Encerrar com uma reserva ativa exigiria manter uma exceção visível até a pessoa resolver a dose.

### Concorrência e reenvio

Ordenar as escritas pela [transação da família](../internal/familia/operacoes.go) e coordenar o encerramento com a [reposição](../internal/agenda/tarefas.go) pelo bloqueio da tarefa. Revalidar a autorização e o estado no servidor. Se a reposição estiver atrasada, gerar os horários devidos antes do corte na mesma transação para preservar os atrasos. Uma recusa por reserva ou conflito desfaz toda a operação. Após sucesso, guardar a autoria e o instante de corte, atualizar Hoje nos aparelhos e preservar o histórico. Encerrar não registra a realização de um cuidado.

| Disputa | Se a outra operação gravar primeiro | Se o encerramento gravar primeiro |
|---|---|---|
| Conclusão ou confirmação de dose | Preservar a atividade, mesmo com horário previsto futuro. Reavaliar as demais reservas. | Recusar ações sobre horários suspensos. Para atrasos mantidos, exigir estado atualizado e as verificações usuais de versão e reserva. |
| Assumir ou liberar dose | Uma reserva ativa impede encerrar. Uma liberação não registra administração e permite encerrar se não houver outra reserva. | Impedir assumir horários suspensos. Nunca liberar automaticamente. |
| Adiamento | Preservar o registro do adiamento. O horário previsto continua determinando o corte. | Recusar o adiamento, mesmo para atrasos mantidos. |
| Reposição ou reinício | Aplicar o corte também aos horários já gerados. | Revalidar a tarefa após o bloqueio, mesmo se ela entrou na lista de reposição antes do encerramento. Não criar novos horários. |

Se dois responsáveis tentarem encerrar, vale o primeiro encerramento gravado. Informar o conflito ao segundo, sem alterar autoria nem corte. O reenvio idêntico e autorizado de qualquer ação já gravada recupera o resultado original sem reabrir a série. Reutilizar a chave com dados diferentes gera conflito. Orientar a atualizar Hoje quando uma ação antiga perder validade. Preservar a mesma resposta para série inexistente ou sem acesso.

Na [fila](../internal/avisos/fila.go), verificar o encerramento ao enfileirar e antes de cada envio, inclusive nas novas tentativas. Cancelar os lembretes da série, inclusive os já enfileirados. Preservar avisos de conclusões registradas e lembretes de outras séries. Um envio já em curso pode chegar depois do encerramento.

## Política de fuso da família

**Aprovada em B2 (D39).** A família começa em `America/Sao_Paulo`. Todos os membros ativos podem consultar o fuso. Só administradores ativos da própria família podem alterá-lo. O valor inicial independe do aparelho de quem cria a família. A restrição de edição segue o modelo dos convites, pois uma alteração pode mudar o dia e os horários exibidos para todos os responsáveis.

Ao trocar de São Paulo para Manaus, uma tarefa diária das 08h de São Paulo aparece às 07h em Manaus. Um aviso com 15 minutos de antecedência aparece às 06h45. Uma nova tarefa marcada para as 08h usa o horário de Manaus. A outra família do mesmo responsável mantém seu próprio fuso.

| Item | Efeito da troca |
|---|---|
| Hoje e histórico | Exibir os instantes no novo fuso. O dia local e o mês de gastos podem mudar. Preservar autoria, instantes registrados e datas civis de nascimento, pesagem e despesa. |
| Novas tarefas e tratamentos | Interpretar os horários no novo fuso da família e gravá-lo na tarefa. |
| Tarefas e tratamentos existentes | Preservar o instante das tarefas únicas. Gerar as repetições diárias e semanais no fuso original, inclusive após reinício e mudanças de horário de verão. O último dia continua inclusivo nesse fuso. |
| Intervalos | Manter as horas decorridas a partir do início original, mesmo quando a hora exibida mudar. |
| Doses e conclusões | Manter a mesma ocorrência, versão, reserva e autoria. Uma troca de fuso não libera uma dose assumida nem registra um cuidado. |
| Avisos | Preservar antecedência, instantes já adiados e fila de envio, sem repetir avisos. Interpretar um novo adiamento no fuso atual da família. |

**Alternativa avaliada.** Reprogramar as pendências futuras de horário fixo manteria as 08h no relógio de Manaus, deslocando o instante em uma hora. Seria preciso conciliar as ocorrências já geradas com as próximas, preservar intervalos e reservas e revisar adiamentos e avisos já enfileirados. Conservar o fuso de cada tarefa evita deslocar tratamentos em curso. Em contrapartida, a hora e até a data exibidas podem mudar. Por exemplo, a última dose prevista para 00h30 de 01/01 em São Paulo aparece às 23h30 de 31/12 em Manaus.

## Detalhes de implementação de C4

Em 27/12/2026, aplicamos D45 e D46 no [serviço da agenda](../internal/agenda/encerramento.go). A [migração 009](../migrations/009_encerramento.sql) guarda o corte em `tarefas.encerrada_em` e vincula `encerramento_id` à operação da mesma família, que identifica o autor. Usar apenas `proxima` nula confundiria encerramento com geração completa. Alterar `fim` perderia a última data original e a precisão do corte dentro do dia.

A [transação da família](../internal/familia/operacoes.go) verifica a permissão específica antes de recuperar um reenvio. O serviço bloqueia a tarefa e, no primeiro envio, verifica se já houve encerramento e se há reserva. Se houver várias, informa a mais antiga com responsável, horário e identificador da ocorrência. Cada reserva precisa de resolução explícita. O servidor usa o mesmo corte com precisão de microssegundos para repor apenas os horários anteriores e gravar o encerramento. A reposição revalida a tarefa sob bloqueio. Os horários já gerados ficam no banco para preservar o histórico e aplicar as regras de leitura e ação em C5.

## Detalhes de implementação de C5

Em 29/12/2026, aplicamos D45 e D47 na [leitura compartilhada da agenda](../internal/agenda/ocorrencias.go). Hoje filtra as pendências pelo instante previsto. A revisão individual e as ações sob bloqueio conferem o mesmo corte. A conclusão tem precedência para preservar o histórico e a autoria de registros antecipados.

Como cada série pode ser encerrada uma única vez, a versão informada ao cliente e conferida na escrita soma um à versão da ocorrência quando há encerramento. Isso invalida formulários antigos sem atualizar em lote as linhas da série. A [transação da família](../internal/familia/operacoes.go) continua recuperando reenvios autorizados antes de validar uma nova ação. O [contrato HTTP](../api/openapi.yaml) mantém os dados do aviso como histórico e identifica o corte por `encerrada_em`.

## Detalhes de implementação de C6

Em 29/12/2026, aplicamos D45 e D48 na [fila de avisos](../internal/avisos/fila.go). A fila exige `tarefas.encerrada_em` nula para criar um lembrete e volta a conferir a série antes de cada envio. Comparar o horário previsto com o corte deixaria passar lembretes de atrasos. Conferir só na criação deixaria passar novas tentativas de avisos antigos.

O processamento marca o lembrete pendente como cancelado quando chega a vez dele. A fila preserva os avisos de conclusão porque eles se vinculam à operação que registrou a atividade. Um envio já em curso pode chegar após o encerramento.

## Detalhes de implementação de C7

Em 29/12/2026, aplicamos D45 e D49 na [API](../api/openapi.yaml) e em [Hoje](../internal/web/app.js). A consulta de ocorrências inclui a identificação da tarefa e a permissão de encerramento para a conta atual. Usar o título confundiria séries homônimas. Usar o identificador da ocorrência limitaria a ação a um único horário. A interface usa a permissão para apresentar a ação e o [serviço](../internal/agenda/encerramento.go) volta a verificá-la sob bloqueio, inclusive no reenvio.

Uma reserva impede o encerramento e a resposta informa o horário no fuso vigente da família. A interface retira a confirmação e oferece atualizar Hoje. Resolver a reserva não dispara o encerramento. É preciso abrir a ação de novo. Se faltar a resposta do servidor, o formulário mantém a chave para repetir o mesmo envio.

## Detalhes de implementação de C2

Em 27/12/2026, conforme D43, a [PWA](../internal/web/app.js) passou a comparar os valores atuais com os iniciais ao pedir o fechamento. Marcar o formulário na primeira edição também exigiria confirmação depois de desfazer todas as mudanças. A confirmação mantém o formulário aberto, inclusive sem conexão. No cadastro de cão, **Guardar rascunho** substitui a guarda automática ao fechar de C1. Assim a pessoa pode interromper o cadastro ou descartá-lo de propósito. Mantêm-se o isolamento por conta e família e os limites da memória da aba.

## Detalhes de implementação de C1

Em 26/12/2026, conforme D42, a [PWA](../internal/web/app.js) passou a guardar o formulário de cadastro alterado em memória na aba, por conta e família. Reaproveitar o formulário mantém a foto e a chave de reenvio sem gravar dados pessoais no armazenamento persistente do navegador. Recarregar a página encerra a edição. Antes de retomar, o aplicativo consulta Hoje porque outra aba pode ter trocado a conta. Isso exige conexão e preserva D04 e D05. A confirmação de sucesso libera apenas o rascunho daquela família.

## Detalhes de implementação de B5

Em 26/12/2026, conforme D35 e D41, o cadastro passou a abrir em uma janela com a família identificada. Manter o formulário depois dos gastos exigia percorrer a agenda e os cartões. Agora o acesso fica antes da agenda. A pessoa também pode pedir o cadastro ao criar a primeira família ou aceitar um convite. Mantemos os dois caminhos de entrada sem cadastro de cão, pois a família pode já ter perfis.

A resposta de sucesso de `POST /familias` e `POST /aceitar` mantém `ok` e inclui o identificador da família. Inferir o destino pelo nome ou pela ordem poderia abrir o grupo errado em caso de nomes iguais ou de outra alteração simultânea. A PWA confere o identificador em Hoje antes de abrir a janela. A ação escolhida vale apenas para aquela entrada.

## Detalhes de implementação de B4

Em 26/12/2026, conforme D41, a PWA passou a enviar o fuso exibido ao agendar tarefas, tratamentos ou adiar avisos. Consultar o fuso apenas ao abrir a janela ou antes de enviar ainda permitiria uma troca concorrente antes da gravação. A [agenda](../internal/agenda/tarefas.go) compara o campo opcional `fuso_anterior` sob o bloqueio da família. Em caso de divergência, a API devolve 409 e a pessoa pode conferir o preenchimento. Mantemos o reenvio de operações já gravadas e a compatibilidade com clientes que omitem o campo. D39 permanece em vigor.

## Detalhes de implementação de B3

Em 25/12/2026, aplicamos D39 e D40 na [API](../api/openapi.yaml). O servidor define o fuso inicial. Para manter a tela atual funcionando até B4, a criação ainda aceita o envio explícito de `America/Sao_Paulo`. Recusar outros valores evita que a família acredite ter cadastrado um horário que o servidor ignorou. Clientes que escolhiam outro fuso na criação precisam fazer a troca após o cadastro.

A mudança usa a [transação compartilhada](../internal/familia/operacoes.go) dos registros da família. O bloqueio da família antes de ler o fuso ordena a troca e os agendamentos concorrentes. O gatilho existente atualiza a revisão uma vez por operação. O reenvio exige a mesma autorização de administrador ativo e devolve a operação original. A comparação com `fuso_anterior` evita sobrescrever um valor diferente do consultado. Comparar a revisão inteira também rejeitaria a troca após uma simples pesagem. Se o fuso mudar e voltar ao mesmo valor, a comparação aceita o pedido.

## Detalhes de implementação da etapa 9

Em 17/12/2026, adotamos as escolhas abaixo para executar D27. Elas complementam D04 e D07 e preservam as decisões anteriores.

- Um ZIP por família usa uma única visão do banco para que JSON, CSV e fotos correspondam ao mesmo estado. Um download por tabela poderia misturar instantes distintos. Qualquer membro ativo pode exportar os dados compartilhados, incluindo os nomes necessários para interpretar a autoria. O ZIP exige espaço temporário no servidor e no aparelho. É preciso protegê-lo depois do download.
- Parar o app durante a cópia interrompe as escritas, inclusive a fila e o agendador. A família perde acesso nesse intervalo. Copiar os volumes em horários distintos poderia deixar fotos ausentes. Usamos o dump lógico do PostgreSQL e o arquivo do volume de fotos, cifrados juntos com chave pública GPG. Isso permite manter a chave de recuperação fora do servidor. O operador escolhe o destino externo e programa a execução. A retenção de 30 dias segue como proposta, sem exclusão automática.
- Restaurar em volumes novos permite revisar a cópia sem sobrescrever a origem. Reativar sessões e convites poderia devolver acesso já revogado depois da cópia. A restauração encerra sessões e remove convites pendentes, assinaturas e fila de avisos. Os responsáveis precisam entrar e habilitar os avisos novamente. O [guia do piloto](piloto.md) descreve os passos de conferência.
- A barra inferior fica no fim do conteúdo de cada família, com acesso pelo topo. No teste de 320 pixels, a barra fixa encobriu parte da ação de conclusão. Manter a barra no fluxo da página libera a área de toque e exige um atalho para chegar às ações rapidamente.

## Detalhes de implementação da etapa 8

Em 16/12/2026, adotamos as escolhas abaixo para executar D26. Elas complementam o plano e preservam as decisões anteriores.

- Guardar o valor em centavos inteiros evita arredondar frações de centavo. A entrada em reais aceita até nove dígitos inteiros e duas casas decimais. O rateio igual distribui o resto, um centavo por cão em ordem crescente de UUID. A ordem de seleção pode mudar entre aparelhos. Uma compra com menos centavos que cães pode gerar cotas de zero.
- A data civil da compra pode ser retroativa e vai até o dia da família. Somar uma vez por compra evita multiplicar o total pelo número de cães. Hoje mostra o mês local corrente e a consulta por mês permite conferir compras anteriores sem carregar o histórico inteiro a cada atualização.
- O pagador deve ser membro ativo no lançamento e pode ser diferente do autor autenticado. A operação compartilhada com os outros domínios garante reenvio por família e autor, atualiza Hoje e preserva a autoria. Compras separadas com chaves distintas podem ter dados iguais. Não há aviso de conclusão de cuidado para despesas.

## Detalhes de implementação da etapa 7

Em 16/12/2026, adotamos as escolhas abaixo para executar D25. Elas complementam D05 e D06. As preferências individuais por tipo de aviso ficam para a evolução do MVP.

- Cada sessão pode ativar Web Push no próprio navegador. Várias sessões permitem vários aparelhos. Vincular a assinatura à sessão permite encerrar os avisos ao sair ou redefinir a senha. Ao entrar novamente, é preciso reativar. A configuração VAPID é opcional para que Hoje funcione sem serviço de push.
- O lembrete vai para a pessoa designada ou, sem atribuição, para todos os responsáveis ativos com avisos habilitados. A conclusão de tarefa ou dose e os registros de refeição ou passeio avisam os demais responsáveis. Um lote gera um aviso por aparelho para evitar repetições. O texto genérico reduz a exposição na tela bloqueada.
- A fila persiste no PostgreSQL. A operação identifica a conclusão e o horário do aviso distingue adiamentos. Assumir e liberar uma dose não geram novos lembretes. O prazo de 15 minutos limita avisos antigos após indisponibilidade. Expirar um aviso mantém intacta a pendência em Hoje.
- Cada conexão SSE compara a revisão das famílias ativas a cada dois segundos no banco. Essa leitura simples atende ao grupo inicial e evita manter uma conexão dedicada com o banco por navegador. A carga cresce com as abas abertas. Se necessário, reavaliar LISTEN/NOTIFY. A reposição periódica da agenda e a passagem do tempo também aparecem na consulta de reserva a cada 30 segundos.

## Detalhes de implementação da etapa 6

Em 16/12/2026, adotamos as escolhas abaixo para executar D24. Elas complementam D23 e mantêm as decisões anteriores.

- Cada tratamento usa uma tarefa da agenda para definir cão, horários e duração. Assim há uma única regra de recorrência. O vínculo com o tratamento bloqueia a conclusão comum. Uma tarefa de texto livre continua sendo uma tarefa, ainda que o título coincida com o nome de um medicamento.
- O nome exato, sem espaços nas pontas, identifica o medicamento na família. Isso evita juntar nomes parecidos por engano. Grafias diferentes levam a históricos distintos na revisão. A dose é um decimal positivo, com até nove dígitos inteiros e seis casas, sem arredondamento. A unidade é texto livre de até 32 caracteres. A atividade preserva esses valores para que o histórico independa do tratamento vigente.
- A atribuição sugere quem vai cuidar. Qualquer membro ativo pode assumir uma dose disponível. Só essa conta pode confirmar ou liberar aquela ocorrência. A versão muda também ao assumir e liberar, impedindo o uso de uma confirmação antiga. Expirar a reserva automaticamente poderia reabrir uma dose já administrada durante uma interrupção. A consequência é que a dose permanece assumida mesmo se a conta perder acesso. A família precisa esclarecer o que ocorreu e recuperar o acesso para resolver a pendência.
- A exclusividade vale por ocorrência. Tratamentos cadastrados separadamente, mesmo com horários iguais, não são reunidos. O aplicativo registra as informações da família e não avalia a prescrição.

## Detalhes de implementação da etapa 5

Em 16/12/2026, a etapa 5 adotou as escolhas abaixo para executar D23. Elas complementam o plano sem substituir decisões anteriores.

- A atribuição é opcional e orienta a família. Restringir a confirmação ao responsável designado impediria a cobertura por outro membro ativo. O histórico guarda quem de fato registrou a conclusão. Uma tarefa de texto livre gera uma atividade própria, sem inferir que houve uma refeição, um passeio ou uma administração de medicamento.
- A atividade vinculada é a fonte da conclusão. Manter um segundo indicador de conclusão na ocorrência exigiria sincronizar os dois estados. A operação, a atividade e o vínculo único são gravados na mesma transação. O adiamento tem versão para impedir que um aparelho sobrescreva a alteração de outro.
- Para limitar o trabalho de cada cadastro, o início aceita até 366 dias no passado e o intervalo usa horas inteiras de 1 a 8.760. A antecedência aceita até sete dias. Gerar oito dias à frente cobre essa antecedência sem criar uma série infinita. O [guia local](local.md) descreve a reposição e a regra de horário de verão.

## Decisões técnicas aprovadas

| ID | Escolha | Motivo e consequência |
|---|---|---|
| D02 (substituída em parte por D17) | Go net/http, html/template, HTMX, CSS e JavaScript pontual | Renderizar páginas e fragmentos no servidor reaproveita validação e reduz ferramentas de build. React ou Vue facilitariam edição local complexa e interação offline, mas acrescentariam estado e sincronização no cliente. Reavaliar se edição offline virar prioridade. |
| D03 | PostgreSQL, pgx, SQL explícito e migrações com Goose | Restrições e transações coordenam os dois celulares. Exige operar e copiar um banco separado. Consultas por domínio dispensam ORM genérico. |
| D04 | Sessões opacas revogáveis, senha com Argon2id e convites por link | Simplifica revogação e dispensa provedor de identidade e envio de e-mail no MVP. Compartilhar o link por canal privado. Recuperação inicial por comando administrativo documentado. |
| D05 | Escrita online, SSE para avisar mudanças e atualização periódica de reserva | Evita enfileirar doses sobre histórico desatualizado. Ao perder conexão, sinalizar indisponibilidade e exigir reconexão. Push é complementar. |
| D06 | Agendador no processo Go com fila persistente no PostgreSQL e Web Push | Sobrevive a reinícios sem Redis ou serviço pago obrigatório. Requer HTTPS, permissão e suporte do aparelho. Entrega pode atrasar. A lista Hoje é a referência. |
| D07 | Um servidor com Docker Compose, volume privado de arquivos e proxy HTTPS | Baixo custo operacional. Banco e arquivos precisam de cópias coordenadas. Rever armazenamento ao distribuir a aplicação. |
