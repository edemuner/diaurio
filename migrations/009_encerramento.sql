-- +goose Up
-- O fim original e a operação de cadastro continuam descrevendo a série.
ALTER TABLE app.tarefas
    ADD COLUMN encerrada_em timestamptz,
    ADD COLUMN encerramento_id uuid UNIQUE,
    ADD FOREIGN KEY (familia_id, encerramento_id) REFERENCES app.operacoes(familia_id, id),
    ADD CONSTRAINT encerramento_valido CHECK (
        (encerrada_em IS NULL AND encerramento_id IS NULL)
        OR (encerrada_em IS NOT NULL AND encerramento_id IS NOT NULL
            AND encerramento_id <> operacao_id AND repeticao <> 'unica' AND proxima IS NULL));

-- +goose Down
-- Não apagar o corte de uma série já encerrada.
ALTER TABLE app.tarefas ADD CONSTRAINT sem_encerramentos CHECK (encerrada_em IS NULL);
ALTER TABLE app.tarefas DROP COLUMN encerramento_id, DROP COLUMN encerrada_em;
