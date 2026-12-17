-- +goose Up
-- O SSE compara apenas as revisões das famílias ativas da sessão.
ALTER TABLE app.familias ADD COLUMN revisao bigint NOT NULL DEFAULT 0;

-- +goose StatementBegin
CREATE FUNCTION app.mudou() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    UPDATE app.familias SET revisao=revisao+1 WHERE id=NEW.familia_id;
    RETURN NULL;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER mudou AFTER INSERT OR UPDATE ON app.membros FOR EACH ROW EXECUTE FUNCTION app.mudou();
CREATE TRIGGER mudou AFTER INSERT ON app.caes FOR EACH ROW EXECUTE FUNCTION app.mudou();
CREATE TRIGGER mudou AFTER INSERT ON app.pesagens FOR EACH ROW EXECUTE FUNCTION app.mudou();
CREATE TRIGGER mudou AFTER INSERT ON app.operacoes FOR EACH ROW EXECUTE FUNCTION app.mudou();

CREATE TABLE app.assinaturas (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    sessao bytea NOT NULL UNIQUE REFERENCES app.sessoes ON DELETE CASCADE,
    endpoint text NOT NULL UNIQUE,
    p256dh text NOT NULL,
    auth text NOT NULL
);

CREATE TABLE app.avisos (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    assinatura uuid NOT NULL REFERENCES app.assinaturas ON DELETE CASCADE,
    familia_id uuid NOT NULL REFERENCES app.familias,
    ocorrencia uuid REFERENCES app.ocorrencias,
    operacao uuid,
    previsto timestamptz NOT NULL,
    proxima timestamptz NOT NULL,
    expira timestamptz NOT NULL,
    tentativas integer NOT NULL DEFAULT 0,
    estado text NOT NULL DEFAULT 'pendente' CHECK (estado IN ('pendente','enviado','cancelado','falha')),
    FOREIGN KEY (familia_id,operacao) REFERENCES app.operacoes(familia_id,id),
    CHECK ((ocorrencia IS NULL) <> (operacao IS NULL)),
    UNIQUE (assinatura,ocorrencia,previsto),
    UNIQUE (assinatura,operacao)
);
CREATE INDEX ON app.avisos(proxima) WHERE estado='pendente';
CREATE INDEX ON app.ocorrencias(aviso);

-- Um aviso por lote e aparelho dos demais responsáveis, na transação do registro.
-- +goose StatementBegin
CREATE FUNCTION app.concluiu() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    INSERT INTO app.avisos(assinatura,familia_id,operacao,previsto,proxima,expira)
    SELECT s.id,m.familia_id,p.id,now(),now(),now()+interval '15 minutes'
      FROM app.operacoes p JOIN app.membros m ON m.familia_id=p.familia_id
      JOIN app.sessoes l ON l.usuario_id=m.usuario_id
      JOIN app.assinaturas s ON s.sessao=l.token_hash
     WHERE p.id=NEW.operacao_id AND m.usuario_id<>p.autor AND m.ativo AND l.expira>now()
    ON CONFLICT DO NOTHING;
    RETURN NULL;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER concluiu AFTER INSERT ON app.atividades FOR EACH ROW EXECUTE FUNCTION app.concluiu();

-- +goose Down
DROP TRIGGER concluiu ON app.atividades;
DROP FUNCTION app.concluiu();
DROP INDEX app.ocorrencias_aviso_idx;
DROP TABLE app.avisos, app.assinaturas;
DROP TRIGGER mudou ON app.operacoes;
DROP TRIGGER mudou ON app.pesagens;
DROP TRIGGER mudou ON app.caes;
DROP TRIGGER mudou ON app.membros;
DROP FUNCTION app.mudou();
ALTER TABLE app.familias DROP COLUMN revisao;
