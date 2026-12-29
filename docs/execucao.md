# Execução das pendências do DiÁUrio

Proposta de 18/12/2026 sobre o código de `23275cc` e a fila de 18/12. O bloco A foi autorizado em [D37](decisoes.md) e implementado em 18 e 19/12. A sessão B1 foi executada em 20/12 conforme [D38](decisoes.md). Em 25/12, B2 definiu a [política de fuso (D39)](decisoes.md#política-de-fuso-da-família). B3 aplicou a regra no servidor e na API conforme D40. Em 26/12, [D41](decisoes.md) autorizou B4 e B5 com um agente por etapa. B4 levou o fuso para Configurações e B5 destacou o cadastro de cães. C1 preservou os rascunhos do cadastro conforme [D42](decisoes.md). Em 27/12, C2 concluiu U01 com a confirmação de descarte conforme [D43](decisoes.md). C3 definiu as [regras de encerramento de séries (D45)](decisoes.md#encerramento-de-séries). C4 implementou o encerramento no banco e no serviço da agenda conforme [D46](decisoes.md). Em 29/12, C5 aplicou o corte aos horários já gerados conforme [D47](decisoes.md). C6 suspendeu os lembretes das séries encerradas conforme [D48](decisoes.md). C7 concluiu U02 com a confirmação de encerramento na agenda conforme [D49](decisoes.md). A próxima sessão proposta é **C8 (U03)**. O [estado](STATUS.md) indica o que já foi entregue. Valem as aprovações do [registro de decisões](decisoes.md), os critérios do [plano](plano.md) e os [15 tickets](usabilidade.md). D36 colocou os tickets na fila. Este roteiro não aprova implementação, decisões em aberto nem uso de dados reais.

## Esforço e ordem

**45 sessões e 70–125 horas de trabalho ativo** no cenário base. As 38 sessões de desenvolvimento e definição de regras somam 60–107 h. Outras sete sessões envolvem os responsáveis ou o operador e somam 10–18 h.

| Bloco | Escopo | Sessões | Horas |
|---|---|---:|---:|
| A | Ambiente e acesso, D28 a D32 | 6 | 8–15 |
| B | Configurações e primeiro uso, D33 a D35 | 5 | 9–15 |
| C | Rascunhos, agenda e medicamentos, U01 a U05 | 10 | 16–27 |
| R | Correções com histórico, U06 | 10 | 18–33 |
| E | Navegação, acessibilidade e identificação, U07 a U13 | 7 | 9–17 |
| V | Observação com os responsáveis, H01 e H02 | 2 | 2–4 |
| P | Piloto, pendências das etapas 7 e 9 | 5 | 8–14 |
| **Total** | **Cenário base** | **45** | **70–125** |

A estimativa inicial de A e B era de **11 sessões e 17–30 h**. Concluímos os dois blocos e as sessões C1 a C7. Restam 27 sessões estimadas em 41–75 h. D39 e D45 mantêm o cenário base. As regras de correção de R1 seguem em aberto.

As faixas são estimativas iniciais por complexidade, sem medições de sessões anteriores. Elas indicam horas de trabalho ativo de um agente por sessão, incluindo leitura, alteração, testes, revisão, documentação e publicação. Em V e P contam as horas de condução e registro da atividade, sem multiplicar pelo número de participantes. Excluem espera por decisões, infraestrutura, CI, disponibilidade das pessoas e correção de defeitos novos. O ensaio P5 ocupa um dia de calendário. Recalibrar com horas e contexto observados em A1 a A3 e na primeira alteração de banco.

Seguir as linhas em ordem dentro de cada bloco. Começar por A e B, depois C e R (prioridade alta), depois E (média). A coluna **Depende de** destaca vínculos técnicos, além do ponto de partida comum. Se uma decisão atrasar, avançar nas linhas independentes autorizadas. V pode ocorrer com dados fictícios antes de mudar os fluxos observados. Preparar a infraestrutura de P em paralelo. Repetir a validação afetada se a versão instalada mudar. A fila inteira de usabilidade não é pré-requisito do piloto.

## Uma sessão por linha

- Usar uma conversa nova com o ID da linha, a revisão de partida e a referência ao aceite. Seguir [AGENTS.md](../AGENTS.md) e a [skill](../.agents/skills/diaurio/SKILL.md). Ler só o bloco relevante deste roteiro. Os módulos Go e os arquivos de interface ficam em `internal/`. Os diretórios `api/`, `deploy/` e `tests/` ficam na raiz.
- Como referência de planejamento, em uma janela de 64 mil tokens reservar até 20 mil para instruções e documentação de retomada, até 10 mil para código e testes selecionados e pelo menos 34 mil para edição, diagnóstico, revisão e fechamento. São orçamentos aproximados. Em outras janelas, reservar pelo menos metade após a leitura inicial. Buscar por função e rota. Só `web/app.js`, `api/openapi.yaml` e `tests/e2e/familia.cjs` somam cerca de 118 kB.
- Se a leitura passar da metade da janela ou surgir outra regra de negócio, dividir antes de ampliar o trabalho. Separar persistência e testes, contrato HTTP e interface, conforme necessário. Deixar cada parte testável, sem expor uma operação incompleta. Ao restarem 25% da janela, priorizar verificação e passagem para a próxima sessão.
- Para retomar, registrar em [STATUS](STATUS.md) ID, escopo concluído, decisão ou bloqueio, testes e resultado, esforço observado e próximo ID. Usar o commit publicado como base da próxima sessão. Marcar o ticket em [usabilidade](usabilidade.md) só após o aceite completo de todas as partes.

### Exemplo de pedido após autorização do escopo

> Execute apenas A1 conforme o roteiro de execução e os critérios de D28 no plano. Confira as duas configurações do Compose, a consulta no DBeaver, a persistência e a saúde após reiniciar. Registre a evidência e o próximo ID. Encerre conforme AGENTS.md.

## A • Ambiente e acesso

| ID | Origem | Horas | Depende de | Entrega e verificação |
|---|---|---|---|---|
| A1 | D28 | 1–2 | Compose e DBeaver locais | Criar o override em `deploy/` e atualizar o [guia](local.md). Conferir só `127.0.0.1:15432` no desenvolvimento e nenhuma porta do banco na base. Sem encaminhador, consultar `app.caes` antes e depois do reinício, conferir dados e saúde. |
| A2 | D29 | 1–2 | — | Em `web/app.js`, tratar início da tentativa e validação nativa. Alternar login e cadastro nas duas ordens. Só o erro atual recebe foco. Preservar dados seguros e aviso de rede. |
| A3 | D30 | 1–2 | A2 | Em `familia/contas.go` e `web/json.go`, distinguir conflito de e-mail no cadastro. Testar 409 no campo certo com orientação, sem revelar outros dados. |
| A4 | D30 | 2–3 | A3 | Mapear as demais mensagens genéricas por operação, ajustar as causas comprovadas e orientar nova tentativa quando incertas. Conferir conflitos de refeição, ocorrência e chave, além de indisponibilidade e acesso negado. |
| A5 | D31 | 2–4 | A3 | Coordenar cadastro e sessão em `familia/contas.go` e `web/app.go`. Adaptar `submit`, `home` e os testes que entram manualmente. Conferir Hoje, convite com aceite explícito, recarga, saída e ausência de sessão na recusa. |
| A6 | D32 | 1–2 | A5 | Ajustar `newPassword`, textos e diagnóstico. Cadastro e redefinição aceitam 8 e 50, recusam 7 e 51 pontos de código, inclusive emojis. Testar login legado acima de 50. |

## B • Configurações e primeiro uso

| ID | Origem | Horas | Depende de | Entrega e verificação |
|---|---|---|---|---|
| B1 | D33 | 2–3 | — | Em `web/index.html` e `web/app.js`, abrir Configurações a partir de Hoje, mesmo sem família, e voltar. Separar instalação e notificações. Testar permissão e serviço ausente. Deixar o estado reutilizável por C9. |
| B2 | D34 | 1–2 | — | Preparar decisão sobre fuso inicial, autorização e séries existentes. Comparar conservar o fuso gravado em cada tarefa com recalcular pendências futuras. Incluir intervalos, doses assumidas, adiamentos e avisos. Registrar a escolha quando aprovada. |
| B3 | D34 | 2–4 | Decisão de B2 | Em `familia/grupos.go` e HTTP, criar só com o nome usando `America/Sao_Paulo` e restringir a alteração a administradores ativos. Validar fuso IANA, isolamento, concorrência, reenvio e virada da data em duas famílias. Conferir a revisão usada pelo SSE e a preservação das séries conforme D39. |
| B4 | D34 | 2–3 | B1, B3 | Retirar fuso de Nova família. Exibir família e fuso em Configurações, permitir ajuste conforme D39 e conferir Hoje, mês das despesas e agenda nas duas contas. Testar um formulário de agendamento aberto durante a troca e uma série com data final no fuso anterior. |
| B5 | D35 | 2–3 | A5 | Destacar Cadastrar cão em `family` e no primeiro acesso. Retomar após criação ou convite, identificando a família. Testar membro comum, zero, um e três cães, agenda cheia e duas famílias. |

**Resultado de B2.** A [decisão D39](decisoes.md#política-de-fuso-da-família) preserva o fuso das tarefas existentes. Foram dispensadas as sessões opcionais B3a e B3b (4–8 h) para recalcular ocorrências e conciliar reservas, adiamentos e fila de avisos.

## C • Rascunhos, agenda e medicamentos

| ID | Origem | Horas | Depende de | Entrega e verificação |
|---|---|---|---|---|
| C1 | U01 | 2–3 | B5 | Em `home`, `renderHome` e `refresh`, proteger o perfil em edição ao salvar outro passeio e receber atualização remota. Testar perda de sessão sem expor o rascunho a outra conta. |
| C2 | U01 | 1–2 | C1 | Tratar fechamento de janela alterada por botão e Esc em `panel`. Testar cancelar descarte, confirmar descarte e fechar após sucesso. |
| C3 | U02 | 1–2 | — | Definir com o solicitante quem encerra, instante de corte, pendências vencidas e tratamento de reserva ativa. Descrever conflitos com conclusão, adiamento e reposição. Exigir resolução explícita de dose assumida. |
| C4 | U02 | 2–4 | [D45](decisoes.md#encerramento-de-séries) | Modelar o encerramento em migração e serviço de agenda, ainda sem rota pública. Testar autorização, corte inclusivo, bloqueio por reserva ativa, reenvio, reposição simultânea e reinício. Preservar histórico e impedir geração futura. |
| C5 | U02 | 2–3 | C4 | Em `agenda/ocorrencias.go` e `saude/tratamentos.go`, tratar horários já gerados. Conferir listagem, ações antigas e disputa com reserva ou confirmação de dose. |
| C6 | U02 | 2–3 | C5 | Em `avisos/fila.go`, verificar suspensão tanto ao enfileirar quanto ao despachar. Conferir lembrete já na fila e adiamento, mantendo avisos válidos de outra série. |
| C7 | U02 | 2–3 | C6 | Expor operação HTTP e confirmação na interface. Testar tarefa e tratamento em dois aparelhos simulados, cancelamento da ação, conflito, reserva resolvida e histórico após reinício. |
| C8 | U03 | 2–3 | — | Em `dogCard` e `reviewDose`, abrir doses previstas do cão e separar Novo tratamento. Testar zero e várias doses, revisão atualizada e reserva da outra conta. |
| C9 | U04 | 1–2 | B1 | Reusar `pushState` em tarefa e tratamento. Conferir ativo, desativado, bloqueado e sem serviço, com caminho de ativação quando possível. |
| C10 | U05 | 1–2 | Política de B2 | Em `newTask`, sugerir futuro local ou pedir escolha. Testar noite, meia-noite, fuso diferente do celular e passado intencional. |

## R • Correções com histórico

O ticket U06 tem três entregas funcionais. Hoje `caes/caes.go` compara o reenvio com os valores persistidos, enquanto `despesas/despesas.go` usa operações. Testar o reenvio do pedido original depois da correção em ambos os modelos.

| ID | Origem | Horas | Depende de | Entrega e verificação |
|---|---|---|---|---|
| R1 | U06 | 1–2 | — | Definir campos corrigíveis, permissões, tratamento de fotos, consulta dos valores anteriores e conflito entre edições. Registrar exemplos de antes e depois e efeito na exportação para aprovação. |
| R2 | U06 | 2–4 | Decisão de R1 | Preparar persistência e testes de autoria, versão, valor anterior e reenvio. Verificar migração com dados existentes e isolamento entre famílias. |
| R3 | U06 | 2–4 | R2 | Implementar correção de perfil no serviço e API. Validar nascimento contra pesagens e tratamento da foto conforme decisão. Testar conflito simultâneo. |
| R4 | U06 | 2–3 | R3 | Editar perfil pelo cartão e conferir valor anterior, autor da correção e atualização na segunda conta sem criar outro cão. |
| R5 | U06 | 2–4 | R2 | Implementar consulta necessária para escolher uma pesagem e correção na API. Testar data retroativa, empate de datas e recálculo do peso mais recente. |
| R6 | U06 | 2–3 | R5 | Selecionar e corrigir pesagem na interface. Conferir autoria, valor anterior e cartão após reenvio. Gráfico de peso continua fora do escopo. |
| R7 | U06 | 2–4 | R2 | Corrigir compra e rateios em uma transação na API. Conferir centavos, mudança de mês, pagador, três cães, falha parcial e totais sem duplicação. |
| R8 | U06 | 2–3 | R7 | Corrigir pelo extrato e conferir valor anterior, autoria, mês de origem e destino em Hoje e na segunda conta. |
| R9 | U06 | 2–4 | R4, R6, R8 | Conferir e adaptar `exportacao/exportacao.go` e a comparação da restauração. Verificar histórico e anexos conforme R1, privacidade e soma dos valores vigentes. |
| R10 | U06 | 1–2 | R9 | Avaliar refeições e passeios, inclusive lotes e alerta de repetição. Registrar recomendação e estimar eventual implementação separadamente. Medicamentos ficam excluídos. |

## E • Navegação, acessibilidade e identificação

| ID | Origem | Horas | Depende de | Entrega e verificação |
|---|---|---|---|---|
| E1 | U07 | 2–3 | B5, C1 | Em `navigation` e `home`, ligar o topo aos cães e restaurar o cartão após salvar. Conferir o terceiro cão com seis pendências e confirmação visível. |
| E2 | U08 | 1–2 | C2 | Em `panel`, devolver o foco a quem abriu Histórico ou Ver gastos. Testar botão e Esc, inclusive após atualização de Hoje. |
| E3 | U09 | 1–2 | C7, C8 | Identificar controles por cão e tarefa em `dogCard` e `schedule`. Conferir nomes na lista do leitor de tela com três cães. |
| E4 | U10 | 1–3 | — | Separar `download` do bloqueio global de `perform`. Simular ZIP lento, falha e repetição. Abrir Histórico durante a espera e impedir download duplicado. |
| E5 | U11 | 2–3 | A5 | Em `home` e `preview`, identificar a conta e permitir troca preservando o convite. Conferir aceite explícito, expiração e reuso em aparelho compartilhado. |
| E6 | U12 | 1–2 | A6 | Incluir Esqueci minha senha e conferir as orientações contra a [recuperação administrativa](local.md#recuperação-administrativa). |
| E7 | U13 | 1–2 | E4 | Identificar a família nas ações e diferenciar ZIPs do mesmo dia sem dados pessoais no nome. Usar cães homônimos em duas famílias. |

## V • Observação com os responsáveis

Reservar uma sessão por hipótese com os dois responsáveis, um de cada vez, e três cães fictícios. Preferir V1 antes de alterar a seleção em grupo e V2 antes de R6, para observar a experiência atual. Registrar versão, comportamento e decisão sem dados pessoais. Mudanças decorrentes da observação serão estimadas após os resultados.

| ID | Origem | Horas | Depende de | Entrega e verificação |
|---|---|---|---|---|
| V1 | H01 | 1–2 | Participantes | Pedir passeio para dois cães sem explicar a seleção. Comparar o pedido com os cães gravados, anotar hesitações e decidir sobre seleção inicial ou resumo. |
| V2 | H02 | 1–2 | Participantes | Pedir que localizem uma pesagem anterior sem indicar o caminho. Se houver confusão, testar Histórico de cuidados e registrar se o nome esclarece o conteúdo. |

## P • Preparação e validação do piloto

Seguir o [guia do piloto](piloto.md) e o [roteiro nos celulares](local.md#demonstração-nos-dois-celulares). Os scripts já existem. As faixas pressupõem servidor, domínio, destino externo e aparelhos disponíveis. Usar dados fictícios durante a validação.

| ID | Origem | Horas | Depende de | Entrega e verificação |
|---|---|---|---|---|
| P1 | Etapa 7 | 2–4 | Operador e acesso ao servidor | Preparar a versão escolhida com HTTPS e VAPID. Conferir saúde, acesso pelos aparelhos e serviço de avisos sem publicar segredos. |
| P2 | Etapa 7 | 1–2 | P1 e dois celulares | Instalar, verificar lembrete antecipado e conclusão pelo provedor, recusar permissão, consultar pendências e reconectar. Repetir com leitor de tela e fonte ampliada. Anotar versão, atraso ou falha. |
| P3 | Etapa 9 | 2–3 | Operador, chave pública e destino montado | Agendar e conferir backup diário externo, alertas e retorno do app. Definir retenção com o responsável. Os 30 dias são proposta, sem exclusão automática. |
| P4 | Etapa 9 | 2–3 | P3 e ambiente isolado | Restaurar a partir do destino externo. Comparar ZIPs, fotos, autoria, reservas e totais, conferir sessões invalidadas e revisar arquivos sem vínculo. |
| P5 | Etapa 9 | 1–2 | P2, P4 e dois responsáveis | Conduzir [um dia de ensaio](piloto.md#um-dia-com-dois-responsáveis) com três cães. Registrar divergências, pendências, autoria e decisão sobre o piloto. O registro não comprova a realização física do cuidado. |

## Verificação e fechamento

- **Interface.** Executar o cenário pertinente de [Playwright](../tests/e2e/familia.cjs) em tela pequena e nos dois temas. Conferir foco, teclado, rascunho e reenvio quando afetados. Se mudar a PWA, conferir também [instalação](../tests/e2e/instalacao.cjs) e atualização dos recursos do service worker.
- **Servidor e dados.** Testar o domínio, HTTP e [OpenAPI](../api/openapi.yaml) afetados. Para persistência, usar PostgreSQL com [integração e detector de corridas](../deploy/check.sh). Cobrir dois responsáveis, três cães, outra família isolada, autoria, data local, concorrência e reenvio conforme o fluxo. Documentar migração e recuperação. Repetir o [ensaio automatizado](../tests/e2e/piloto.sh) ao alterar exportação ou restauração.
- **Entrega.** Atualizar os guias aplicáveis, conferir links e `git diff --check`, revisar arquivos, fazer commit convencional em português e push para a branch acompanhada conforme D14. Conferir o remoto e registrar evidências e pendências. A integração do GitHub Actions executa `deploy/check.sh`. O ensaio com navegador e GPG tem evidência própria.
- **Limites.** A [evolução após o MVP](plano.md#7-depois-do-mvp) fica fora da estimativa. Para as etapas 2 e 3, a consulta por push dos commits `231403b` e `6c9a3a2` não retornou execuções individuais. Manter a distinção entre validação local histórica e testes da versão atual.
