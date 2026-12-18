package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func main() {
	var args []string
	for _, a := range os.Args[1:] {
		if !strings.HasPrefix(a, "--lang") {
			args = append(args, a)
		}
	}
	cmd := "--help"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version":
		fmt.Println("ara1428 1.0.0")
	case "demo":
		fmt.Println(string(demoJSON()))
	case "check":
		var data []byte
		var err error
		if len(args) > 1 {
			data, err = os.ReadFile(args[1])
		} else {
			data, err = os.ReadFile("/dev/stdin")
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var in SuitInput
		if err := json.Unmarshal(data, &in); err != nil {
			fmt.Fprintf(os.Stderr, "{\"error\":%q}\n", err.Error())
			os.Exit(1)
		}
		res, err := checkSuit(in)
		if err != nil {
			fmt.Fprintf(os.Stderr, "{\"error\":%q}\n", err.Error())
			os.Exit(1)
		}
		b, _ := json.MarshalIndent(res, "", "  ")
		fmt.Println(string(b))
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(chartSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote " + out)
	case "serve":
		serve()
	default:
		fmt.Println("ARA 1428 Spacesuit Systems\nusage: ara1428 demo|check <file.json>|grafico [out.svg]|serve|--version")
	}
}
