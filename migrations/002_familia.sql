-- +goose Up
CREATE TABLE app.usuarios (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    nome text NOT NULL,
    email text UNIQUE NOT NULL,
    sal bytea NOT NULL,
    senha_hash bytea NOT NULL
);
CREATE TABLE app.sessoes (
    token_hash bytea PRIMARY KEY,
    usuario_id uuid NOT NULL REFERENCES app.usuarios,
    expira timestamptz NOT NULL DEFAULT now() + interval '30 days'
);
CREATE INDEX ON app.sessoes(usuario_id);
CREATE TABLE app.familias (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    nome text NOT NULL,
    fuso text NOT NULL
);
CREATE TABLE app.membros (
    familia_id uuid REFERENCES app.familias,
    usuario_id uuid REFERENCES app.usuarios,
    administrador boolean NOT NULL DEFAULT false,
    ativo boolean NOT NULL DEFAULT true,
    PRIMARY KEY (familia_id, usuario_id)
);
CREATE INDEX ON app.membros(usuario_id);
CREATE TABLE app.convites (
    token_hash bytea PRIMARY KEY,
    familia_id uuid NOT NULL,
    criado_por uuid NOT NULL,
    expira timestamptz NOT NULL DEFAULT now() + interval '24 hours',
    aceito_por uuid REFERENCES app.usuarios,
    aceito_em timestamptz,
    FOREIGN KEY (familia_id, criado_por) REFERENCES app.membros,
    CHECK ((aceito_por IS NULL) = (aceito_em IS NULL))
);

-- +goose Down
DROP TABLE app.convites, app.membros, app.familias, app.sessoes, app.usuarios;
