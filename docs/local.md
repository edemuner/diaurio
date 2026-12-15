# Executar o DiÁUrio localmente

Use Docker com Compose v2, shell POSIX, OpenSSL e curl. Execute na raiz do projeto. A primeira compilação requer internet. O Go 1.25 e o PostgreSQL 17 rodam em contêineres.

## Primeira execução

Gere uma senha hexadecimal uma única vez. O Compose lê o arquivo ao lado de compose.yaml. Guarde a senha enquanto usar o volume. Alterar o arquivo depois da inicialização não altera a senha do banco.

```sh
(umask 077 && test ! -e deploy/.env && echo "POSTGRES_PASSWORD=$(openssl rand -hex 24)" > deploy/.env)
export COMPOSE_FILE=deploy/compose.yaml
docker compose up --build --wait
curl -i http://127.0.0.1:8080/healthz
docker compose logs app
```

Em outro terminal, repita o export. Para trocar a porta local, defina PORT em deploy/.env e ajuste a URL. Só a aplicação publica porta em localhost. Use esta configuração apenas para desenvolvimento.

A aplicação recebe DATABASE_URL do Compose. Antes de servir HTTP, a única instância aplica as migrações Goose incorporadas ao binário. A primeira cria o esquema app. Qualifique as tabelas futuras com esse esquema. Para aplicar novas migrações, repita o comando de subida com --build. Em caso de falha, consulte os logs de app e db e confira as versões aplicadas.

```sh
docker compose exec db psql -U diaurio -c 'TABLE goose_db_version'
```

[GET /healthz](../api/openapi.yaml) retorna HTTP 200 com `{"status":"ok"}` ou 503 com `{"status":"unavailable"}` se a consulta ao banco falhar ou exceder dois segundos. Os logs da aplicação são JSON. A rota registra status e duração, sem parâmetros da URL. Ainda não há tela inicial.

Para parar e preservar o volume dados, use `docker compose down`.

## Verificação reproduzível

```sh
sh deploy/check.sh
```

O script usa um projeto temporário, senha aleatória e porta 18081 (ajustável por PORT). Valida banco vazio, reinício, indisponibilidade e recuperação. Executa os testes Go com detector de corridas e um banco de teste separado. Ao sair remove os contêineres e volumes desse projeto. É a mesma verificação configurada no GitHub Actions.

Para repetir apenas os testes no projeto local, use `docker compose run --build --rm test` e depois `docker compose --profile test down`. Fora do Compose, `go test -race ./...` pula a integração se TEST_DATABASE_URL estiver ausente. Aponte essa variável somente para um banco descartável.
