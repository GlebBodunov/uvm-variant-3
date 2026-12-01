// Command assembler reads and translates a UVM assembly program.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/GlebBodunov/uvm-variant-3/src/assembler"
)

const (
	pathCount  = 2
	outputMode = 0o644
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, output io.Writer) error {
	flags := flag.NewFlagSet("assembler", flag.ContinueOnError)
	flags.SetOutput(output)
	testMode := flags.Bool("test", false, "вывести байты команд")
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
	return assemble(flags.Arg(0), flags.Arg(1), *testMode, output)
}

func assemble(sourcePath, outputPath string, testMode bool, output io.Writer) error {
	source, err := os.ReadFile(sourcePath)
	if err != nil {
		return err
	}
	program, err := assembler.Parse(string(source))
	if err != nil {
		return err
	}
	code := assembler.Encode(program)
	if err := os.WriteFile(outputPath, code, outputMode); err != nil {
		return err
	}
	fmt.Fprintf(output, "Размер двоичного файла: %d байт\n", len(code))
	if testMode {
		for offset := 0; offset < len(code); offset += assembler.InstructionSize {
			fmt.Fprintln(output, formatBytes(code[offset:offset+assembler.InstructionSize]))
		}
	}
	return nil
}

func formatBytes(code []byte) string {
	fields := make([]string, len(code))
	for index, value := range code {
		fields[index] = fmt.Sprintf("0x%02X", value)
	}
	return strings.Join(fields, ", ")
}
