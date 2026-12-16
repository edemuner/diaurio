-- +goose Up
CREATE TABLE app.tarefas (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    familia_id uuid NOT NULL,
    operacao_id uuid NOT NULL UNIQUE,
    cao_id uuid NOT NULL,
    responsavel uuid,
    titulo text NOT NULL CHECK (char_length(titulo) BETWEEN 1 AND 120),
    fuso text NOT NULL,
    inicio timestamptz NOT NULL,
    repeticao text NOT NULL CHECK (repeticao IN ('unica','diaria','semanal','intervalo')),
    horas integer NOT NULL,
    fim date,
    antecedencia integer NOT NULL CHECK (antecedencia BETWEEN 0 AND 10080),
    proxima timestamptz,
    CHECK (CASE WHEN repeticao='intervalo' THEN horas BETWEEN 1 AND 8760 ELSE horas=0 END),
    FOREIGN KEY (familia_id, operacao_id) REFERENCES app.operacoes(familia_id, id),
    FOREIGN KEY (familia_id, cao_id) REFERENCES app.caes(familia_id, id),
    FOREIGN KEY (familia_id, responsavel) REFERENCES app.membros,
    UNIQUE (familia_id, cao_id, id)
);
CREATE INDEX ON app.tarefas(proxima) WHERE proxima IS NOT NULL;

CREATE TABLE app.ocorrencias (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    familia_id uuid NOT NULL,
    cao_id uuid NOT NULL,
    tarefa_id uuid NOT NULL,
    prevista timestamptz NOT NULL,
    aviso timestamptz NOT NULL,
    adiamento_id uuid,
    versao integer NOT NULL DEFAULT 1,
    FOREIGN KEY (familia_id, cao_id, tarefa_id) REFERENCES app.tarefas(familia_id, cao_id, id),
    FOREIGN KEY (familia_id, adiamento_id) REFERENCES app.operacoes(familia_id, id),
    UNIQUE (tarefa_id, prevista),
    UNIQUE (familia_id, cao_id, id)
);
CREATE INDEX ON app.ocorrencias(familia_id, prevista);

-- A própria atividade é a conclusão. Não há um segundo estado a sincronizar.
ALTER TABLE app.atividades
    DROP CONSTRAINT atividades_check,
    ADD COLUMN ocorrencia_id uuid UNIQUE,
    ADD FOREIGN KEY (familia_id, cao_id, ocorrencia_id) REFERENCES app.ocorrencias(familia_id, cao_id, id),
    ADD CONSTRAINT atividades_tipo CHECK (
        (tipo = 'refeicao' AND gramas IS NOT NULL AND gramas > 0 AND ocorrencia_id IS NULL)
        OR (tipo = 'passeio' AND gramas IS NULL AND ocorrencia_id IS NULL)
        OR (tipo = 'tarefa' AND gramas IS NULL AND ocorrencia_id IS NOT NULL));

-- +goose Down
-- Reversão apenas antes de registrar conclusões.
ALTER TABLE app.atividades
    DROP CONSTRAINT atividades_tipo,
    ADD CONSTRAINT atividades_check CHECK ((tipo = 'refeicao' AND gramas IS NOT NULL AND gramas > 0)
        OR (tipo = 'passeio' AND gramas IS NULL)),
    DROP COLUMN ocorrencia_id;
DROP TABLE app.ocorrencias, app.tarefas;
