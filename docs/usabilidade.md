# Fila de usabilidade do DiÁUrio • 18/12/2026

Os 15 tickets da revisão entraram na [fila do projeto](STATUS.md#próximos-itens-de-desenvolvimento) conforme [D36](decisoes.md). Cada caixa representa um ticket. Para concluir uma melhoria, verificar os critérios de aceite e registrar o resultado. Para concluir uma validação, registrar o que as pessoas fizeram e a decisão sobre a hipótese.

O agente examinou a interface, as regras do servidor e os testes da versão `23275cc`. Os cenários marcados **Chrome** usaram a interface do projeto com respostas simuladas, dois responsáveis e três cães fictícios em 360 × 740. Os itens marcados **Código** vieram da leitura da implementação. A revisão não mediu a frequência dos problemas com usuários finais nem testou celulares físicos, entrega de notificações ou leitor de tela.

## Prioridade alta

- [x] **U01 · Proteger rascunhos**
  - **Chrome** · Começar o cadastro de um cão e salvar o passeio de outro [recria a tela](https://github.com/edemuner/diaurio/blob/23275cc/internal/web/app.js#L864) e apaga os campos sem aviso.
  - **Aceite.** Repetir a sequência. Preservar o preenchimento ou pedir confirmação antes de descartá-lo. Testar também ao fechar uma janela com alterações.
  - **Concluído em 27/12/2026.** [C1](STATUS.md#c1--rascunhos-de-cadastro-de-cão) preserva o cadastro ao registrar um passeio e ao receber atualizações remotas. [C2](STATUS.md#c2--confirmação-de-descarte) pede confirmação ao fechar pelo botão ou por Esc. É possível continuar editando, descartar ou guardar o cadastro de cão. O envio bem-sucedido fecha a janela diretamente.

- [x] **U02 · Permitir encerrar repetições**
  - **Código** · Uma tarefa ou tratamento sem fim definido [continua gerando horários](https://github.com/edemuner/diaurio/blob/23275cc/internal/agenda/tarefas.go#L131). Não há ação para encerrar a série.
  - **Aceite.** Confirmar o encerramento, suspender ocorrências e avisos futuros e manter o histórico. Resolver explicitamente qualquer dose já assumida.
  - **Regras aprovadas em 27/12/2026.** [C3 (D45)](decisoes.md#encerramento-de-séries) definiu quem pode encerrar, o corte imediato, a manutenção dos atrasos sem lembretes e o bloqueio por dose assumida. O [roteiro](execucao.md#c--rascunhos-agenda-e-medicamentos) distribui a implementação e os testes entre C4 e C7.
  - **Concluído em 29/12/2026.** [C7](STATUS.md#c7--encerramento-de-séries-em-hoje) levou o encerramento à agenda. Verificamos cancelamento, disputa entre responsáveis, resolução de reserva e histórico após reinício. [C6](STATUS.md#c6--lembretes-de-séries-encerradas) verificou a suspensão dos lembretes.

- [ ] **U03 · Separar doses previstas de novos tratamentos**
  - **Chrome** · [Medicamento](https://github.com/edemuner/diaurio/blob/23275cc/internal/web/app.js#L289) abre sempre o cadastro de tratamento. Quem procura a dose do dia pode criar outro tratamento por engano.
  - **Aceite.** Abrir pelo cartão do cão, identificar a dose prevista e revisá-la. Oferecer **Novo tratamento** como ação separada.

- [ ] **U04 · Informar o estado real das notificações**
  - **Chrome** · [Tarefas e tratamentos](https://github.com/edemuner/diaurio/blob/23275cc/internal/web/index.html#L270) exibem uma mensagem fixa de indisponibilidade, mesmo havendo [consulta de estado](https://github.com/edemuner/diaurio/blob/23275cc/internal/web/app.js#L991).
  - **Aceite.** Conferir os textos com avisos ativos, desativados, bloqueados e sem serviço configurado. Indicar como ativá-los quando possível.

- [ ] **U05 · Evitar atrasos por padrão**
  - **Chrome** · [Nova tarefa](https://github.com/edemuner/diaurio/blob/23275cc/internal/web/app.js#L330) sugere 08h do dia corrente mesmo à noite. Salvar o valor sugerido pode gerar uma pendência já atrasada.
  - **Aceite.** Abrir à noite e perto da meia-noite. Sugerir um horário futuro no fuso da família ou solicitar a escolha. Permitir uma data passada intencional.

- [ ] **U06 · Permitir corrigir lançamentos**
  - **Código** · A [interface](https://github.com/edemuner/diaurio/blob/23275cc/internal/web/index.html#L179) e as [rotas](https://github.com/edemuner/diaurio/blob/23275cc/internal/web/app.go#L90) não oferecem correção de perfil, peso, despesa, refeição ou passeio. Um erro de digitação pode permanecer no histórico.
  - **Aceite.** Começar por perfil, peso e despesa. Conferir a autoria da correção e os valores anteriores, sem duplicar lançamentos ou totais. Avaliar refeições e passeios em seguida. O escopo deste ticket exclui medicamentos.


## Prioridade média

- [ ] **U07 · Acessar os cães rapidamente e manter a posição**
  - **Chrome** · Com seis pendências, o primeiro cão aparece a 1.699 pixels do topo. [Atalhos da família](https://github.com/edemuner/diaurio/blob/23275cc/internal/web/app.js#L598) leva ao menu no fim. Salvar um passeio do terceiro cão [volta ao topo](https://github.com/edemuner/diaurio/blob/23275cc/internal/web/app.js#L728).
  - **Aceite.** Chegar diretamente aos cães pelo topo e continuar no cartão do terceiro cão após salvar, com confirmação visível.

- [ ] **U08 · Restaurar o foco ao fechar janelas**
  - **Chrome** · Ao fechar [Histórico ou Ver gastos](https://github.com/edemuner/diaurio/blob/23275cc/internal/web/app.js#L104), o foco passa para o corpo da página. Quem usa teclado perde o ponto de navegação.
  - **Aceite.** Fechar pelo botão e pela tecla Esc. O foco deve retornar ao botão que abriu a janela.

- [ ] **U09 · Identificar cada ação pelo nome acessível**
  - **Chrome** · Os [cartões](https://github.com/edemuner/diaurio/blob/23275cc/internal/web/index.html#L186) e as [tarefas](https://github.com/edemuner/diaurio/blob/23275cc/internal/web/app.js#L454) repetem botões sem identificar a qual cão ou tarefa pertencem.
  - **Aceite.** Conferir na lista de controles do leitor de tela nomes como “Refeição de Mel” e “Concluir escovação de Lua”.

- [ ] **U10 · Manter a navegação durante a exportação**
  - **Chrome** · Durante um [download simulado lento](https://github.com/edemuner/diaurio/blob/23275cc/internal/web/app.js#L573), [todos os 44 botões](https://github.com/edemuner/diaurio/blob/23275cc/internal/web/app.js#L822) ficaram desativados.
  - **Aceite.** Abrir o histórico durante a geração do ZIP. Mostrar o andamento e impedir downloads duplicados da mesma exportação.

- [ ] **U11 · Mostrar a conta que aceitará o convite**
  - **Código** · A [confirmação do link](https://github.com/edemuner/diaurio/blob/23275cc/internal/web/app.js#L666) identifica a família, mas omite a conta ativa. Em aparelho compartilhado, alguém pode aceitar com a conta errada.
  - **Aceite.** Abrir o link com outra conta conectada, identificar a conta e permitir trocá-la sem perder o convite. Manter o aceite explícito no fluxo atual por link.

- [ ] **U12 · Orientar a recuperação de senha**
  - **Código** · A [tela de entrada](https://github.com/edemuner/diaurio/blob/23275cc/internal/web/index.html#L125) omite o caminho de [recuperação administrativa](local.md#recuperação-administrativa).
  - **Aceite.** Oferecer **Esqueci minha senha** com instruções para solicitar ajuda pelo procedimento disponível.

- [ ] **U13 · Diferenciar famílias em ações e downloads**
  - **Código** · Janelas como [Refeição](https://github.com/edemuner/diaurio/blob/23275cc/internal/web/app.js#L161) omitem a família e [arquivos exportados no mesmo dia](https://github.com/edemuner/diaurio/blob/23275cc/internal/web/app.js#L589) têm nomes iguais.
  - **Aceite.** Usar duas famílias com cães de mesmo nome. Identificar a família antes de salvar e diferenciar os ZIPs sem incluir dados pessoais nos nomes dos arquivos.

## Validação com usuários

- [ ] **H01 · Testar se a seleção inicial de todos os cães induz a erros**
  - O formulário [marca todos os cães](https://github.com/edemuner/diaurio/blob/23275cc/internal/web/app.js#L171). Com três cães fictícios, pedir a cada responsável que registre um passeio apenas para dois deles, sem explicar a seleção.
  - **Aceite.** Comparar os cães solicitados com os selecionados ao salvar. Registrar hesitações e enganos e decidir se é preciso mudar a seleção inicial ou mostrar um resumo antes de confirmar.

- [ ] **H02 · Verificar o que as pessoas esperam encontrar em Histórico**
  - Pedir a cada responsável que procure uma pesagem anterior sem sugerir onde procurar. O [Histórico](https://github.com/edemuner/diaurio/blob/23275cc/internal/web/app.js#L121) atual exibe atividades.
  - **Aceite.** Registrar onde a pessoa procurou e o que esperava encontrar. Se houver confusão, testar o nome **Histórico de cuidados** e registrar se ele esclarece o conteúdo. Distinguir a mudança de rótulo da consulta de pesagens anteriores prevista no [plano](plano.md#7-depois-do-mvp).
