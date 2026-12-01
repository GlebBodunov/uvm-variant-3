// Command assembler reads and translates a UVM assembly program.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/GlebBodunov/uvm-variant-3/src/assembler"
)

const pathCount = 2

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, output io.Writer) error {
	flags := flag.NewFlagSet("assembler", flag.ContinueOnError)
	flags.SetOutput(output)
	testMode := flags.Bool("test", false, "вывести поля команд")
	flags.Usage = func() {
		fmt.Fprintln(output, "Использование: ./run.sh [--test] исходник выходной_файл")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return nil
		}
		return err
	}
	if flags.NArg() != pathCount {
		flags.Usage()
		return fmt.Errorf("укажи путь к исходному и выходному файлам")
	}
	source, err := os.ReadFile(flags.Arg(0))
	if err != nil {
		return err
	}
	program, err := assembler.Parse(string(source))
	if err != nil {
		return err
	}
	if *testMode {
		for _, instruction := range program {
			fmt.Fprintln(output, instruction)
		}
	}
	return nil
}
