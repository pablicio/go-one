package main

import (
	"debug/buildinfo"
	"fmt"
	"os"
	"os/exec"
)

func main() {
	out, err := exec.Command("./leme-casa.exe",
		"-versao").Output()
	if err != nil {
		fmt.Println("não rodou:", err)
		os.Exit(1)
	}
	fmt.Print(string(out))
	info, err := buildinfo.ReadFile("leme-casa.exe")
	if err != nil {
		fmt.Println("não leu:", err)
		os.Exit(1)
	}
	for _, s := range info.Settings {
		if s.Key == "GOARCH" && s.Value != "386" {
			fmt.Println("GOARCH errado:", s.Value)
			os.Exit(1)
		}
	}
	fmt.Println("ok:", info.GoVersion)
}
