package main

type Balanca interface {
	Le() (int, error)
}

type daIrene struct{}

func (d *daIrene) Le() (int, error) { return 0, nil }

func usa(b Balanca) {}

func main() {
	usa(daIrene{})
}
