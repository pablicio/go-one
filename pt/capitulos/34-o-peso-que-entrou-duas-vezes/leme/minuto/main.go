package main

import (
	"fmt"
	"time"
)

func main() {
	a := time.Date(2026, 4, 29, 4, 52, 59, 0, time.UTC)
	b := time.Date(2026, 4, 29, 4, 53, 5, 0, time.UTC)
	c := time.Date(2026, 4, 29, 4, 52, 10, 0, time.UTC)
	d := time.Date(2026, 4, 29, 4, 52, 41, 0, time.UTC)
	fmt.Println(c.Truncate(time.Minute).Equal(
		d.Truncate(time.Minute)))
	fmt.Println(a.Truncate(time.Minute).Equal(
		b.Truncate(time.Minute)))
	fmt.Println(b.Sub(a), b.Sub(a).Abs() < 3*time.Minute)
	fmt.Println(a.Sub(b), a.Sub(b).Abs())
}
