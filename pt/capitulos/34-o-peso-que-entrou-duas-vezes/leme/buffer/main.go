package main

import (
	"fmt"
	"io"
)

// serialDeMentira entrega as leituras em pedaços, como a porta
// serial, que manda o que chegou até aquele instante.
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

func main() {
	s := &serialDeMentira{pedacos: []string{"38240", "512"}}
	buf := make([]byte, 5)
	for {
		n, err := s.Read(buf)
		if err != nil {
			break
		}
		fmt.Printf("n=%d buf=%q buf[:n]=%q\n", n, buf, buf[:n])
	}
}
