package main

import (
	"bytes"
	"fmt"
	"io"
)

type serialDeMentira struct {
	pedacos []string
}

func (s *serialDeMentira) Read(p []byte) (int, error) {
	if len(s.pedacos) == 0 {
		return 0, io.EOF
	}
	n := copy(p, s.pedacos[0])
	s.pedacos = s.pedacos[1:]
	return n, nil
}

func leLeitura(r io.Reader) (string, error) {
	var tudo []byte
	buf := make([]byte, 5)
	for {
		n, err := r.Read(buf)
		tudo = append(tudo, buf[:n]...)
		if i := bytes.IndexByte(tudo, '\n'); i >= 0 {
			return string(tudo[:i]), nil
		}
		if err != nil {
			return "", err
		}
	}
}

func main() {
	fmt.Println(leLeitura(&serialDeMentira{
		pedacos: []string{"382", "40\n"}}))
	fmt.Println(leLeitura(&serialDeMentira{
		pedacos: []string{"382"}}))
}
