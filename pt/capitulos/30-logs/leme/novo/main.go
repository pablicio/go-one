package main

import (
	"log/slog"
	"os"
	"time"

	"leme/ticket"
)

func main() {
	slog.Info("pesado", "placa", "QHK4B21", "kg", 38240)
	slog.Debug("detalhe que não aparece")
	t := slog.New(slog.NewTextHandler(os.Stdout, nil))
	t.Info("pesado", "placa", "QHK4B21", "kg", 38240)
	t.Warn("atrasado", "placa", "RTA9C03", "espera", 17*time.Second)
	opts := &slog.HandlerOptions{Level: slog.LevelDebug}
	j := slog.New(slog.NewJSONHandler(os.Stdout, opts))
	j.Debug("leitura", "kg", 38230)
	j.Error("recusado", "placa", "MLP2D44", "codigo", 422)
	sp, _ := time.LoadLocation("America/Sao_Paulo")
	tk := ticket.Ticket{Placa: "QHK4B21",
		Estavel: time.Date(2026, 4, 23, 4, 52, 10, 0, sp)}
	tk.Pesa(38240)
	t.Info("pesado", "ticket", tk)
}
