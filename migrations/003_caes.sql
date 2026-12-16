-- +goose Up
CREATE TABLE app.caes (
    id uuid PRIMARY KEY,
    familia_id uuid NOT NULL,
    autor uuid NOT NULL,
    nome text NOT NULL CHECK (nome <> ''),
    nascimento date,
    perfil jsonb NOT NULL,
    foto text,
    criado_em timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (familia_id, autor) REFERENCES app.membros,
    UNIQUE (familia_id, id)
);
CREATE TABLE app.pesagens (
    id uuid PRIMARY KEY,
    familia_id uuid NOT NULL,
    cao_id uuid NOT NULL,
    autor uuid NOT NULL,
    dia date NOT NULL,
    gramas integer NOT NULL CHECK (gramas > 0),
    ordem bigint GENERATED ALWAYS AS IDENTITY,
    FOREIGN KEY (familia_id, autor) REFERENCES app.membros,
    FOREIGN KEY (familia_id, cao_id) REFERENCES app.caes(familia_id, id)
);
CREATE INDEX ON app.pesagens(cao_id, dia DESC, ordem DESC);

-- +goose Down
DROP TABLE app.pesagens, app.caes;
