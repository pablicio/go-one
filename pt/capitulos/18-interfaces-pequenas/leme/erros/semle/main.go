package main

type Balanca interface {
	Le() (int, error)
}

type quebrada struct{}

func (q quebrada) Leia() (int, error) { return 0, nil }

func usa(b Balanca) {}

func main() {
	usa(quebrada{})
}
