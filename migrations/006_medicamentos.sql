-- +goose Up
CREATE TABLE app.medicamentos (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    familia_id uuid NOT NULL REFERENCES app.familias,
    nome text NOT NULL CHECK (char_length(nome) BETWEEN 1 AND 120),
    UNIQUE (familia_id, nome),
    UNIQUE (familia_id, id)
);

-- A tarefa define o cão, a duração, a frequência e o aviso do tratamento.
CREATE TABLE app.tratamentos (
    tarefa_id uuid PRIMARY KEY,
    familia_id uuid NOT NULL,
    cao_id uuid NOT NULL,
    medicamento_id uuid NOT NULL,
    dose numeric NOT NULL CHECK (dose > 0 AND dose < 1000000000 AND scale(dose) <= 6),
    unidade text NOT NULL CHECK (char_length(unidade) BETWEEN 1 AND 32),
    FOREIGN KEY (familia_id, cao_id, tarefa_id) REFERENCES app.tarefas(familia_id, cao_id, id),
    FOREIGN KEY (familia_id, medicamento_id) REFERENCES app.medicamentos(familia_id, id)
);

ALTER TABLE app.ocorrencias
    ADD COLUMN assumida_por uuid,
    ADD FOREIGN KEY (familia_id, assumida_por) REFERENCES app.membros;

ALTER TABLE app.atividades
    ADD COLUMN medicamento text,
    ADD COLUMN dose numeric,
    ADD COLUMN unidade text,
    DROP CONSTRAINT atividades_tipo,
    ADD CONSTRAINT atividades_tipo CHECK (
        (tipo = 'medicamento' AND gramas IS NULL AND ocorrencia_id IS NOT NULL
            AND medicamento IS NOT NULL AND dose IS NOT NULL AND dose > 0 AND unidade IS NOT NULL)
        OR (medicamento IS NULL AND dose IS NULL AND unidade IS NULL AND (
            (tipo = 'refeicao' AND gramas IS NOT NULL AND gramas > 0 AND ocorrencia_id IS NULL)
            OR (tipo = 'passeio' AND gramas IS NULL AND ocorrencia_id IS NULL)
            OR (tipo = 'tarefa' AND gramas IS NULL AND ocorrencia_id IS NOT NULL))));

-- +goose Down
-- Impede transformar tratamentos existentes em tarefas comuns.
ALTER TABLE app.tratamentos ADD CONSTRAINT sem_tratamentos CHECK (false);
ALTER TABLE app.atividades
    DROP CONSTRAINT atividades_tipo,
    DROP COLUMN medicamento, DROP COLUMN dose, DROP COLUMN unidade,
    ADD CONSTRAINT atividades_tipo CHECK (
        (tipo = 'refeicao' AND gramas IS NOT NULL AND gramas > 0 AND ocorrencia_id IS NULL)
        OR (tipo = 'passeio' AND gramas IS NULL AND ocorrencia_id IS NULL)
        OR (tipo = 'tarefa' AND gramas IS NULL AND ocorrencia_id IS NOT NULL));
ALTER TABLE app.ocorrencias DROP COLUMN assumida_por;
DROP TABLE app.tratamentos, app.medicamentos;
