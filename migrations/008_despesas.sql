-- +goose Up
CREATE TABLE app.despesas (
    familia_id uuid NOT NULL,
    operacao_id uuid NOT NULL,
    data date NOT NULL,
    categoria text NOT NULL CHECK (categoria IN (
        'Ração', 'Petiscos', 'Medicamentos', 'Consultas veterinárias', 'Vacinas',
        'Exames', 'Banhos e tosas', 'Brinquedos', 'Acessórios', 'Outros')),
    pagador uuid NOT NULL,
    centavos bigint NOT NULL CHECK (centavos BETWEEN 1 AND 99999999999),
    PRIMARY KEY (familia_id, operacao_id),
    FOREIGN KEY (familia_id, operacao_id) REFERENCES app.operacoes(familia_id, id),
    FOREIGN KEY (familia_id, pagador) REFERENCES app.membros
);
CREATE INDEX ON app.despesas(familia_id, data);

CREATE TABLE app.rateios (
    familia_id uuid NOT NULL,
    operacao_id uuid NOT NULL,
    cao_id uuid NOT NULL,
    centavos bigint NOT NULL CHECK (centavos >= 0),
    PRIMARY KEY (familia_id, operacao_id, cao_id),
    FOREIGN KEY (familia_id, operacao_id) REFERENCES app.despesas,
    FOREIGN KEY (familia_id, cao_id) REFERENCES app.caes(familia_id, id)
);
CREATE INDEX ON app.rateios(familia_id, cao_id);

-- +goose Down
-- Não descarte lançamentos e suas chaves de reenvio.
ALTER TABLE app.despesas ADD CONSTRAINT sem_despesas CHECK (false);
DROP TABLE app.rateios, app.despesas;
