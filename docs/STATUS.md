# Estado do DiÁUrio

Atualizado em 15/12/2026.

**Plano v1 aprovado em 15/12/2026.** Etapa 1 verificada localmente e no GitHub Actions. Etapa 2 concluída e verificada localmente.

## Concluído

- [Requisitos do MVP e das próximas versões](requisitos.md) documentados.
- [Plano v1](plano.md) preparado com arquitetura, modelo de dados, fluxos, testes e nove etapas.
- [Decisões e propostas](decisoes.md) registradas, incluindo a autorização para o repositório público.
- [Instruções para novas sessões](../AGENTS.md) e [skill do projeto](../.agents/skills/diaurio/SKILL.md) disponíveis no Git local.
- [Repositório público no GitHub](https://github.com/edemuner/diaurio) criado em 15/12/2026. O primeiro `git push -u origin main` publicou a documentação até o commit `05854b6` e configurou o acompanhamento de `origin/main`.
- Plano v1 aprovado sem ressalvas em 15/12/2026, conforme [D09](decisoes.md).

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

## Próxima etapa

Etapa 3 do [plano](plano.md). Cadastrar três cães com fotos e pesagens e conferir cartões, idade e estado vazio em tela pequena nos dois temas. Autoria, data local e reenvio dos registros de cuidados entram a partir da etapa 4.
