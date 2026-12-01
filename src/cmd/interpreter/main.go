// Command interpreter runs a binary UVM program and saves a CSV memory dump.
package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/GlebBodunov/uvm-variant-3/src/assembler"
	"github.com/GlebBodunov/uvm-variant-3/src/uvm"
)

const argumentCount = 4

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) != argumentCount {
		return errors.New("использование: ./run.sh interpret программа.bin дамп.csv начало конец")
	}
	start, err := parseAddress(args[2])
	if err != nil {
		return err
	}
	end, err := parseAddress(args[3])
	if err != nil {
		return err
	}
	if start > end {
		return errors.New("начальный адрес должен быть не больше конечного")
	}
	code, err := os.ReadFile(args[0])
	if err != nil {
		return err
	}
	memory, err := uvm.Execute(code)
	if err != nil {
		return err
	}
	return saveDump(args[1], memory, start, end)
}

func parseAddress(text string) (uint32, error) {
	value, err := strconv.ParseUint(text, 10, assembler.AddressBits)
	if err != nil {
		return 0, fmt.Errorf("недопустимый адрес %q", text)
	}
	return uint32(value), nil
}

func saveDump(path string, memory uvm.Memory, start, end uint32) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	return errors.Join(memory.WriteCSV(file, start, end), file.Close())
}
