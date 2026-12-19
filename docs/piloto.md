# Piloto familiar

Siga o [guia local](local.md) para preparar o ambiente. No piloto, defina `export COMPOSE_FILE=deploy/compose.yaml` antes de subir os serviços para manter o banco sem porta publicada. Antes do uso com dados reais, valide [a instalação e os avisos nos dois celulares](local.md#demonstração-nos-dois-celulares), programe a cópia externa e ensaie a recuperação. Registre data, versões dos navegadores, resultado e falhas sem nomes, fotos ou segredos no Git.

## Exportar uma família

Na família desejada, use **Atalhos da família → Mais → Baixar ZIP**. Qualquer membro ativo pode fazer o download. Guarde o ZIP em local privado e criptografado. O arquivo baixado está em texto claro e pode permanecer na pasta de downloads do aparelho. Confira se o navegador terminou de salvá-lo.

O [contrato HTTP](../api/openapi.yaml) descreve `GET /exportacao?familia=UUID`. Cada tabela tem um arquivo JSON e um CSV em UTF-8 com cabeçalho. O JSON mantém nulos e o texto original. No CSV, ausências ficam vazias e textos que começam com sinais de fórmula recebem um apóstrofo. Para evitar interpretações automáticas, importe os campos de texto como texto na planilha.

- `familia` traz o fuso. `membros` relaciona identificadores e nomes, inclusive de antigos responsáveis, para interpretar a autoria. E-mails, credenciais, convites, tokens, chaves de reenvio e assinaturas de avisos ficam fora.
- `caes` inclui o caminho de cada JPEG em `fotos/`. Fotos idênticas compartilham um arquivo. `pesagens` inclui todas as medições em gramas, em ordem de data e lançamento.
- `operacoes` identifica o autor de cada registro. Cruze `operacao_id` com `id`. Consulte `tarefas`, `ocorrencias`, `medicamentos`, `tratamentos` e `atividades` para reconstruir a agenda e o histórico. Uma conclusão aponta para `ocorrencia_id`. Doses usam texto decimal. Os instantes estão em UTC e as datas civis usam AAAA-MM-DD.
- `despesas` e `rateios` usam centavos de real. Some as cotas por operação e compare com o valor da compra.

O servidor prepara o ZIP em espaço temporário privado. Em caso de erro 503, confira o espaço, a conexão com o banco e a presença e integridade das fotos. Use o ID da requisição no [diagnóstico](local.md#investigar-uma-requisição). O navegador precisa de espaço para o pacote. A exportação serve para consulta e comparação. A recuperação completa exige o backup administrativo.

## Backup diário

No servidor Linux, use Bash, Docker Compose v2, GNU tar, flock e GnuPG. Execute na raiz do projeto, com o mesmo usuário e o mesmo `COMPOSE_PROJECT_NAME` da instalação. Na instalação padrão, deixe essa variável vazia. Reserve espaço em armazenamento temporário protegido para o banco e as fotos. Use um destino externo montado, com acesso restrito, confiável e monitorado. O script também aceita diretório local para ensaios.

1. Em equipamento separado, crie ou escolha uma chave GPG com capacidade de criptografia. Guarde a chave privada e a senha em local seguro, fora do servidor. Importe somente a chave pública no servidor com `gpg --import publica.asc`. Confira a impressão digital completa de 40 dígitos hexadecimais com o titular. Guarde também a configuração do ambiente e as chaves VAPID separadamente.
2. Escolha uma janela sem cuidados agendados. Avise os responsáveis e interrompa tarefas administrativas que gravem no banco ou nas fotos. O [script](../deploy/backup.sh) para a instância única do app, incluindo agenda e fila, mantém o PostgreSQL em execução, copia o banco e o volume de fotos e religa a mesma instância. O serviço fica indisponível nesse intervalo. O arquivo final só aparece após a criptografia. Os temporários em claro ficam em uma pasta privada em `TMPDIR` e são removidos na saída normal.
3. Execute o comando abaixo com o destino montado e a impressão digital conferida. Verifique a volta de Hoje e da rota de saúde. Se houver interrupção, confira `docker compose ps` e, se necessário, use `docker compose start app` e revise os temporários.

```bash
export COMPOSE_FILE=deploy/compose.yaml
mountpoint -q /mnt/backup-externo &&
  bash deploy/backup.sh /mnt/backup-externo/diaurio "$IMPRESSAO_GPG"
curl -fsS --retry-connrefused --retry 10 http://127.0.0.1:8080/healthz
```

Para agendar, adapte este exemplo no crontab do operador. Defina o PATH com Docker e GPG, o diretório do projeto, a montagem, a chave pública e o horário local do servidor. Configure alerta de falha, de ausência da cópia diária e de indisponibilidade do app.

```cron
15 3 * * * cd /srv/diaurio && mountpoint -q /mnt/backup-externo && bash deploy/backup.sh /mnt/backup-externo/diaurio IMPRESSAO_GPG
```

O prazo de 30 dias segue como proposta. O script não apaga cópias anteriores. Monitore espaço, validade da chave e acesso ao destino. Uma cópia diária pode perder registros posteriores à última execução. Repita a restauração em ambiente isolado periodicamente e antes de trocar de servidor.

## Restaurar em instalação limpa

Em equipamento isolado com a chave privada, use o código da versão copiada e um backup de procedência verificada. Quem tiver a chave pública também consegue produzir um arquivo criptografado. Confira a origem antes de restaurar. Reserve uma porta livre em loopback. Use outro perfil de navegador ou equipamento para a cópia, pois cookies de localhost podem ser compartilhados entre portas.

```bash
export COMPOSE_FILE=deploy/compose.yaml
export COMPOSE_PROJECT_NAME=diaurio-recuperacao
export VAPID_PRIVATE_KEY='' VAPID_EMAIL='' PORT=18090
export POSTGRES_PASSWORD="$(openssl rand -hex 24)"
bash deploy/restaurar.sh /caminho/da/copia.tar.gpg "$COMPOSE_PROJECT_NAME"
curl -fsS http://127.0.0.1:18090/healthz
```

Guarde a nova senha antes de encerrar o terminal se for manter os volumes. O [script de restauração](../deploy/restaurar.sh) recusa o projeto padrão, nomes inválidos e destinos que já tenham contêineres ou volumes da aplicação. A restauração do PostgreSQL ocorre em uma transação. O script invalida todas as sessões e convites pendentes. Isso remove também as assinaturas e a fila antiga. Ele extrai as fotos, confere o SHA-256 de cada arquivo referenciado e só então sobe o app com VAPID desativado. Um arquivo sem referência pode decorrer de falha durante o cadastro. Revise os vínculos antes de removê-lo.

Se falhar, não suba o app manualmente. Preserve a origem, confira o erro, a chave, o espaço e a integridade da cópia. Para repetir, use um projeto novo. Para parar a cópia sem perder volumes, use `docker compose -p diaurio-recuperacao down`.

Entre novamente e confira os cartões, fotos, histórico, reservas de dose, responsáveis e totais. Compare com a exportação feita na origem sem alterações entre as cópias, usando `cmp antes.zip depois.zip`. Se houver diferença, compare os arquivos internos. A reposição da agenda ao iniciar pode acrescentar ocorrências se o horizonte de datas avançou.

Antes de uma troca definitiva, interrompa a instalação antiga e confira o que ocorreu desde o backup, inclusive mudanças de senha e de acesso. Reconcilie os cuidados com os responsáveis antes de registrar outra dose. Um registro não comprova a realização física do cuidado. Reconfigure o proxy HTTPS, o backup externo e o VAPID apenas na instalação escolhida. Cada aparelho precisa entrar e ativar os avisos outra vez. Refaça os convites necessários.

## Ensaio automatizado

Use uma máquina de teste com Chrome, Node.js 24, npm, Python 3, OpenSSL, curl e as ferramentas do backup. Deixe as portas 18089 e 18090 livres ou defina `PILOT_PORT` e `RESTORE_PORT`. Instale as dependências fora do repositório.

```bash
deps=$(mktemp -d)
npm install --prefix "$deps" playwright-core@1.66.0 axe-core@4.14.1
NODE_PATH="$deps/node_modules" bash tests/e2e/piloto.sh
```

O [ensaio](../tests/e2e/piloto.sh) cria projetos descartáveis, dados fictícios e uma chave GPG temporária sem senha para uso exclusivo do teste. Simula o destino externo em um diretório temporário local. Ao sair, remove os projetos, volumes e arquivos criados pelo ensaio. Não deixe que o teste atravesse a meia-noite em São Paulo.

1. O [teste da PWA](../tests/e2e/instalacao.cjs) instala e remove o app em um perfil temporário e simula dois avisos no Chrome.
2. O [dia em família](../tests/e2e/familia.cjs) começa com dois responsáveis, três cães e pesagens. Registra refeições e passeios, adia e conclui uma tarefa, disputa uma dose fictícia e registra gastos compartilhados e individuais. Testa reenvio, perda de rede, sincronização e uma terceira conta isolada. A data e a hora dos registros são as do ensaio. As ações são executadas em sequência, sem esperar 24 horas.
3. O axe-core examina cadastro com erro, revisão da dose e Hoje nos temas claro e escuro. O roteiro usa teclado para conferir foco, descrição do erro e atalhos da família. Repita nos aparelhos com fonte ampliada e leitor de tela. Confira a ordem dos títulos, os rótulos, a leitura do erro e a identificação de quem assumiu a dose. A auditoria automática cobre parte dos critérios de acessibilidade.
4. Os dois responsáveis recebem ZIPs iguais. O script copia o banco e as fotos com a aplicação parada, restaura em volumes novos e testa a recusa de sobrescrita. A [comparação](../tests/e2e/comparar.py) exige igualdade dos ZIPs da origem e da cópia e confere também os arquivos internos, o acesso às fotos, a autoria, a dose e os rateios.

## Um dia com dois responsáveis

Faça primeiro o ensaio com uma família de teste, sem misturar o histórico real. Para a validação nos aparelhos, use dois perfis individuais e a mesma origem HTTPS. Use somente dados fictícios nas simulações.

| Momento | Ações e resultado esperado |
|---|---|
| Início do dia | Ana cadastra Mel, Lua e Bento com fotos e pesos. João aceita o convite. Os dois conferem a família, a data local e os três cartões. |
| Manhã | Ana registra uma refeição para os três com porções distintas. João confere os horários, a autoria e as porções. Ao tentar repetir, revisa o aviso e cancela. |
| Meio do dia | João registra um passeio. Ana adia o aviso de uma tarefa atribuída a João. Ele verifica a mudança, registra a conclusão e Ana confere o histórico. |
| Tarde | Os dois abrem o mesmo horário de um tratamento fictício. Só um assume a ocorrência. Interrompam e retomem a simulação. O outro deve ver a reserva. Simulem a confirmação e confiram uma única entrada no histórico. |
| Fim do dia | Ana registra R$ 90,02 de ração pagos por João. Confiram o rateio e o total do mês. Revisem pendências, alertas e históricos nos dois aparelhos. Baixem a exportação e façam o ensaio de recuperação sem novas escritas. |

No piloto com a família, registrem apenas cuidados que de fato ocorreram. Se houver dúvida sobre uma dose, esclareçam o ocorrido entre os responsáveis antes de agir. Ao final, anotem as falhas de sincronização, os alertas que não chegaram, as dificuldades de leitura e qualquer divergência entre as telas. Mantenham evidências com dados pessoais fora do repositório.
