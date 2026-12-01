// Command interpreter runs a binary UVM program and saves a CSV memory dump.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/GlebBodunov/uvm-variant-3/src/uvm"
)

const argumentCount = 4

func main() {
	if err := run(os.Args[1:]); err != nil {
		if err == flag.ErrHelp {
			return
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	flags := flag.NewFlagSet("interpreter", flag.ContinueOnError)
	dataPath := flags.String("data", "", "загрузить начальные данные из CSV")
	flags.Usage = func() {
		fmt.Fprintln(os.Stderr, "Использование: ./run.sh interpret [--data CSV] программа.bin дамп.csv начало конец")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != argumentCount {
		flags.Usage()
		return errors.New("ожидаются пути к программе и дампу, начальный и конечный адреса")
	}
	return interpret(flags.Args(), *dataPath)
}

func interpret(args []string, dataPath string) error {
	start, err := uvm.ParseAddress(args[2])
	if err != nil {
		return err
	}
	end, err := uvm.ParseAddress(args[3])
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
	initial, err := loadMemory(dataPath)
	if err != nil {
		return err
	}
	memory, err := uvm.ExecuteWithMemory(code, initial)
	if err != nil {
		return err
	}
	return saveDump(args[1], memory, start, end)
}

func loadMemory(path string) (uvm.Memory, error) {
	if path == "" {
		return nil, nil
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return uvm.ReadCSV(file)
}

func saveDump(path string, memory uvm.Memory, start, end uint32) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	return errors.Join(memory.WriteCSV(file, start, end), file.Close())
}
