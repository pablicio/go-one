package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	f, err := os.Open("../leituras.txt")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	n := 0
	for sc.Scan() {
		n++
		fmt.Printf("%d %q\n", n, sc.Text())
	}
	fmt.Println(sc.Err())

	dados, _ := os.ReadFile("../leituras.txt")
	linhas := strings.Split(string(dados), "\n")
	fmt.Println(len(linhas))
	campos := strings.Split(linhas[0], ";")
	_, err = strconv.Atoi(campos[2])
	fmt.Println(err)

	g, _ := os.Open("../leituras-ruins.txt")
	defer g.Close()
	sc = bufio.NewScanner(g)
	for sc.Scan() {
		fmt.Printf("%q\n", sc.Text())
	}
	sp, _ := time.LoadLocation("America/Sao_Paulo")
	a, _ := time.Parse("15:04:05", "04:52:10")
	b, _ := time.ParseInLocation("15:04:05", "04:52:10", sp)
	fmt.Println(a, "|", b)
	fmt.Println(strings.TrimPrefix("\ufeffQHK4B21", "\ufeff"))
	_, err = time.Parse("15:04:05", "5:17:03")
	fmt.Println(err)
	r := bufio.NewScanner(strings.NewReader("a\nb\nc"))
	k := 0
	for r.Scan() {
		k++
	}
	fmt.Println(k)
	longa := strings.Repeat("x", 70000)
	r = bufio.NewScanner(strings.NewReader(longa + "\nfim\n"))
	for r.Scan() {
		fmt.Println(len(r.Text()))
	}
	fmt.Println(r.Err())
}
