package avisos

import (
	"context"
	"database/sql"
	"log/slog"
	"time"
)

type Queue struct {
	DB   *sql.DB
	Log  *slog.Logger
	Send func(context.Context, Delivery) int
}

func (q Queue) Run(ctx context.Context) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	for {
		if err := q.Process(ctx); err != nil && ctx.Err() == nil {
			q.Log.Error("falha ao processar fila de avisos")
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// A ocorrência persiste até a hora de enfileirar. A janela também cobre reinícios.
// O instante do aviso muda ao adiar, mas permanece igual ao assumir ou liberar.
func (q Queue) Process(ctx context.Context) error {
	_, err := q.DB.ExecContext(ctx, `INSERT INTO app.avisos(assinatura,familia_id,ocorrencia,previsto,proxima,expira)
 SELECT s.id,o.familia_id,o.id,o.aviso,o.aviso,o.aviso+interval '15 minutes'
 FROM app.ocorrencias o JOIN app.tarefas t ON t.id=o.tarefa_id
 JOIN app.membros m ON m.familia_id=o.familia_id AND m.ativo
 JOIN app.sessoes l ON l.usuario_id=m.usuario_id AND l.expira>now()
 JOIN app.assinaturas s ON s.sessao=l.token_hash
 WHERE o.aviso BETWEEN now()-interval '15 minutes' AND now()
 AND t.encerrada_em IS NULL
 AND (t.responsavel IS NULL OR t.responsavel=m.usuario_id)
 AND NOT EXISTS (SELECT FROM app.atividades a WHERE a.ocorrencia_id=o.id)
 ON CONFLICT DO NOTHING`)
	if err != nil {
		return err
	}
	if _, err = q.DB.ExecContext(ctx, `DELETE FROM app.avisos WHERE expira<now()-interval '1 day'`); err != nil {
		return err
	}
	for range 100 {
		ok, err := q.next(ctx)
		if !ok || err != nil {
			return err
		}
	}
	return nil
}

func (q Queue) next(ctx context.Context) (bool, error) {
	var d Delivery
	var attempt int
	// Reserva curta. Após interrupção outra instância pode recuperar o envio.
	err := q.DB.QueryRowContext(ctx, `UPDATE app.avisos SET proxima=now()+interval '1 minute',tentativas=tentativas+1
 WHERE id=(SELECT id FROM app.avisos WHERE estado='pendente' AND proxima<=now()
 ORDER BY proxima,id LIMIT 1 FOR UPDATE SKIP LOCKED)
 RETURNING id,tentativas`).Scan(&d.ID, &attempt)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	var delay int
	s := &d.Subscription
	err = q.DB.QueryRowContext(ctx, `SELECT s.endpoint,s.p256dh,s.auth,
 CASE WHEN v.ocorrencia IS NULL THEN 'conclusao' ELSE 'lembrete' END,
 floor(extract(epoch FROM v.expira-now()))::int, floor(extract(epoch FROM now()-v.previsto))::int
 FROM app.avisos v JOIN app.assinaturas s ON s.id=v.assinatura
 JOIN app.sessoes l ON l.token_hash=s.sessao AND l.expira>now()
 JOIN app.membros m ON m.usuario_id=l.usuario_id AND m.familia_id=v.familia_id AND m.ativo
 WHERE v.id=$1 AND v.expira>now() AND (v.operacao IS NOT NULL OR EXISTS(
 SELECT FROM app.ocorrencias o JOIN app.tarefas t ON t.id=o.tarefa_id
 WHERE o.id=v.ocorrencia AND o.familia_id=v.familia_id AND o.aviso=v.previsto
 AND t.encerrada_em IS NULL
 AND (t.responsavel IS NULL OR t.responsavel=m.usuario_id)
 AND NOT EXISTS (SELECT FROM app.atividades a WHERE a.ocorrencia_id=o.id)))`, d.ID).
		Scan(&s.Endpoint, &s.Keys.P256dh, &s.Keys.Auth, &d.Kind, &d.TTL, &delay)
	if err != nil && err != sql.ErrNoRows {
		return false, err
	}
	state := "cancelado"
	if err == nil && attempt <= 5 {
		code := q.Send(ctx, d)
		if code < 200 || code >= 300 || delay > 30 {
			q.Log.Warn("entrega de aviso", "status", code, "atraso_s", delay, "tentativa", attempt)
		}
		switch {
		case code == 404 || code == 410:
			_, err = q.DB.ExecContext(ctx, `DELETE FROM app.assinaturas WHERE id=(SELECT assinatura FROM app.avisos WHERE id=$1)`, d.ID)
			return true, err
		case code >= 200 && code < 300:
			state = "enviado"
		case attempt < 5 && (code == 0 || code == 408 || code == 429 || code >= 500):
			state = "pendente"
		default:
			state = "falha"
		}
	}
	_, err = q.DB.ExecContext(ctx, `UPDATE app.avisos SET estado=$2 WHERE id=$1 AND tentativas=$3`, d.ID, state, attempt)
	return true, err
}
