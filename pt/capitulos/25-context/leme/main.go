package main

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"time"

	"leme/ticket"
)

var ErrCaminhaoSaiu = errors.New("caminhão saiu da plataforma")

// balancaDaCasa estabiliza depois de algumas leituras.
type balancaDaCasa struct {
	leituras int
	kg       int
}

func (b *balancaDaCasa) Le(ctx context.Context) (int, error) {
	t := time.NewTicker(20 * time.Millisecond)
	defer t.Stop()
	for i := 1; ; i++ {
		select {
		case <-ctx.Done():
			fmt.Println("  balança parou na leitura", i)
			return 0, ctx.Err()
		case <-t.C:
			if i >= b.leituras {
				return b.kg, nil
			}
		}
	}
}

func main() {
	ctx := context.Background()
	fmt.Println(ctx.Err())

	b := &balancaDaCasa{leituras: 3, kg: 38240}
	c1, cancel := context.WithTimeout(ctx, 150*time.Millisecond)
	defer cancel()
	fmt.Println(b.Le(c1))

	lenta := &balancaDaCasa{leituras: 50, kg: 41005}
	c2, cancel2 := context.WithTimeout(ctx, 150*time.Millisecond)
	defer cancel2()
	kg, err := lenta.Le(c2)
	fmt.Println(kg, err, errors.Is(err, context.DeadlineExceeded))

	c3, cancel3 := context.WithCancel(ctx)
	go func() {
		time.Sleep(70 * time.Millisecond)
		cancel3()
	}()
	kg, err = lenta.Le(c3)
	fmt.Println(kg, err, errors.Is(err, context.Canceled))

	c4, cancel4 := context.WithCancelCause(ctx)
	go func() {
		time.Sleep(70 * time.Millisecond)
		cancel4(ErrCaminhaoSaiu)
	}()
	_, err = lenta.Le(c4)
	fmt.Println(err, "|", context.Cause(c4))

	pai, cancelPai := context.WithTimeout(ctx,
		100*time.Millisecond)
	defer cancelPai()
	filho, cancelFilho := context.WithTimeout(pai, time.Hour)
	defer cancelFilho()
	prazo, _ := filho.Deadline()
	fmt.Println(time.Until(prazo) < time.Second)
	_, err = lenta.Le(filho)
	fmt.Println(err)

	time.Sleep(50 * time.Millisecond)
	fmt.Println("goroutines vivas:", runtime.NumGoroutine())
	select {
	case <-c1.Done():
		fmt.Println("c1:", c1.Err())
	default:
		fmt.Println("c1 ainda vivo")
	}
	cancel()
	fmt.Println("c1 depois do cancel:", c1.Err())

	fora, cancelFora := context.WithCancelCause(ctx)
	go func() {
		time.Sleep(70 * time.Millisecond)
		cancelFora(ErrCaminhaoSaiu)
	}()
	tk := ticket.Ticket{Placa: "RTA9C03"}
	fmt.Println(pesaTicket(fora, lenta, &tk), tk.Estado)
}

func pesaTicket(
	ctx context.Context, b *balancaDaCasa, t *ticket.Ticket,
) error {
	ctx, cancel := context.WithTimeout(ctx, ticket.Prazo)
	defer cancel()
	kg, err := b.Le(ctx)
	if err != nil {
		return fmt.Errorf("%s: %w", t.Placa, context.Cause(ctx))
	}
	t.Pesa(kg)
	return nil
}
