-- +goose Up
CREATE TABLE app.operacoes (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    familia_id uuid NOT NULL,
    autor uuid NOT NULL,
    chave uuid NOT NULL,
    pedido_hash bytea NOT NULL,
    FOREIGN KEY (familia_id, autor) REFERENCES app.membros,
    UNIQUE (familia_id, autor, chave),
    UNIQUE (familia_id, id)
);

CREATE TABLE app.atividades (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    familia_id uuid NOT NULL,
    operacao_id uuid NOT NULL,
    cao_id uuid NOT NULL,
    tipo text NOT NULL,
    instante timestamptz NOT NULL,
    gramas integer,
    notas text NOT NULL,
    ordem bigint GENERATED ALWAYS AS IDENTITY,
    FOREIGN KEY (familia_id, operacao_id) REFERENCES app.operacoes(familia_id, id),
    FOREIGN KEY (familia_id, cao_id) REFERENCES app.caes(familia_id, id),
    UNIQUE (operacao_id, cao_id),
    CHECK ((tipo = 'refeicao' AND gramas IS NOT NULL AND gramas > 0)
        OR (tipo = 'passeio' AND gramas IS NULL))
);

CREATE INDEX ON app.atividades(familia_id, cao_id, tipo, instante DESC, ordem DESC);
CREATE INDEX ON app.atividades(familia_id, cao_id, instante DESC, ordem DESC);

-- +goose Down
DROP TABLE app.atividades, app.operacoes;
