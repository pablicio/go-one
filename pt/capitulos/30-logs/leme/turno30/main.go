package main

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"time"

	"leme/ticket"
)

// logDaManha escreve um log sem a hora da máquina: a hora que
// importa à Talita é a da pesagem, que vem no ticket.
func logDaManha(w io.Writer) *slog.Logger {
	semHora := func(_ []string, a slog.Attr) slog.Attr {
		if a.Key == slog.TimeKey {
			return slog.Attr{}
		}
		return a
	}
	return slog.New(slog.NewTextHandler(w,
		&slog.HandlerOptions{ReplaceAttr: semHora}))
}

func main() {
	sp, _ := time.LoadLocation("America/Sao_Paulo")
	dia := func(h, m, s int) time.Time {
		return time.Date(2026, 4, 23, h, m, s, 0, sp)
	}
	log := logDaManha(os.Stdout)
	a := ticket.Ticket{Placa: "QHK4B21", Estavel: dia(4, 52, 10)}
	a.Pesa(38240)
	log.Info("pesado", "ticket", a)
	b := ticket.Ticket{Placa: "RTA9C03", Estavel: dia(5, 17, 3)}
	b.Pesa(41005)
	log.Warn("atrasado", "ticket", b, "espera", 17*time.Second)
	c := ticket.Ticket{Placa: "MLP2D44", Estavel: dia(5, 40, 0)}
	c.Pesa(61000)
	log.Error("recusado", "ticket", c, "codigo", 422,
		"motivo", "acima do limite")

	texto := logDaManha(os.Stdout).Handler()
	json := slog.NewJSONHandler(os.Stdout, nil)
	ambos := slog.New(dois{texto, json})
	ambos.Info("pesado", "ticket", a)
	nativo := slog.New(slog.NewMultiHandler(texto, json))
	nativo.Info("pesado", "ticket", a)
}

type dois struct{ a, b slog.Handler }

func (d dois) Enabled(c context.Context, l slog.Level) bool {
	return d.a.Enabled(c, l) || d.b.Enabled(c, l)
}

func (d dois) Handle(c context.Context, r slog.Record) error {
	return errors.Join(d.a.Handle(c, r.Clone()),
		d.b.Handle(c, r.Clone()))
}

func (d dois) WithAttrs(as []slog.Attr) slog.Handler {
	return dois{d.a.WithAttrs(as), d.b.WithAttrs(as)}
}

func (d dois) WithGroup(n string) slog.Handler {
	return dois{d.a.WithGroup(n), d.b.WithGroup(n)}
}
