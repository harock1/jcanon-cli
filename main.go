package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, `jcanon:`, err)
		os.Exit(1)
	}
}

func run(args []string, stdin io.Reader, stdout io.Writer) error {
	inputPath, outPath, err := parseArgs(args)
	if err != nil {
		return err
	}
	var data []byte
	if inputPath == `-` {
		data, err = io.ReadAll(stdin)
	} else {
		data, err = os.ReadFile(inputPath)
	}
	if err != nil {
		return err
	}
	canonical, err := Canonicalize(data)
	if err != nil {
		return err
	}
	canonical = append(canonical, '\n')
	if outPath == "" {
		_, err = stdout.Write(canonical)
		return err
	}
	return os.WriteFile(outPath, canonical, 0o644)
}

func parseArgs(args []string) (string, string, error) {
	var input string
	var out string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == `--out` || arg == `-o`:
			if i+1 >= len(args) {
				return "", "", fmt.Errorf(`option %s needs a path`, arg)
			}
			i++
			out = args[i]
		case strings.HasPrefix(arg, `--out=`):
			out = strings.TrimPrefix(arg, `--out=`)
			if out == "" {
				return "", "", fmt.Errorf(`option --out needs a path`)
			}
		case arg == `-h` || arg == `--help`:
			return "", "", fmt.Errorf(`usage: jcanon <input.json> [--out output.json]`)
		case arg == `-`:
			if input != "" {
				return "", "", fmt.Errorf(`unexpected argument %s`, arg)
			}
			input = arg
		case strings.HasPrefix(arg, `-`):
			return "", "", fmt.Errorf(`unknown option %s`, arg)
		default:
			if input != "" {
				return "", "", fmt.Errorf(`unexpected argument %s`, arg)
			}
			input = arg
		}
	}
	if input == "" {
		return "", "", fmt.Errorf(`missing input file`)
	}
	return input, out, nil
}
