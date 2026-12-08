package main

func so(c chan<- int) {
	<-c
}

func main() {}
