package main

import (
	"fmt"
	"time"
)

func main() {
	sp, err := time.LoadLocation("America/Sao_Paulo")
	fmt.Println(sp, err)
	estavel := time.Date(2026, time.March, 13, 4, 52, 10, 0, sp)
	fmt.Println(estavel)
	fmt.Println(estavel.Format("15:04"), estavel.Format("15:04:05"))
	fmt.Println(estavel.Format("02/01/2006 15:04"))
	fmt.Println(estavel.Format("HH:MM"), estavel.Format("03:04"))
	fmt.Println(estavel.Format("2006-01-02"))
	fmt.Println(estavel.Format("DD/MM/YYYY"))
	fmt.Println(estavel.Weekday())

	enviado := estavel.Add(16 * time.Second)
	espera := enviado.Sub(estavel)
	fmt.Println(espera, espera > 15*time.Second, espera.Seconds())
	prazo := estavel.Add(15 * time.Second)
	fmt.Println(enviado.After(prazo), prazo.Format("15:04:05"))

	horas := []string{"04:31", "4:31", "04:52", "4h31", ""}
	for _, h := range horas {
		t, err := time.Parse("15:04", h)
		fmt.Println(h, "->", t.Format("15:04"), err)
	}
	a, _ := time.Parse("15:04", "4:31")
	b, _ := time.Parse("15:04", "04:50")
	fmt.Println(a.Before(b))
	fmt.Println(time.Duration(90)*time.Second, 1500*time.Millisecond)
	fmt.Println(time.Duration(15))
	inicio := time.Date(2026, time.March, 13, 4, 52, 50, 0, sp)
	fim := time.Date(2026, time.March, 13, 4, 53, 7, 0, sp)
	fmt.Println(fim.Sub(inicio), fim.Sub(inicio) > 15*time.Second)
	tarde := time.Date(2026, time.March, 13, 15, 20, 5, 0, sp)
	fmt.Println(tarde.Format("15:04"), tarde.Format("03:04"),
		tarde.Format("2006-01-02"),
		tarde.Add(-15*time.Second).Format("15:04:05"))
	var zero time.Time
	fmt.Println(zero, zero.IsZero())
	t0, _ := time.Parse("15:04", "04:52")
	fmt.Println(t0)
	d, err := time.ParseDuration("15s")
	fmt.Println(d, err)
	fmt.Printf("%T %d\n", d, d)
}
