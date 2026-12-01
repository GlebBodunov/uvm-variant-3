package uvm

import (
	"encoding/csv"
	"fmt"
	"io"
	"slices"
	"strconv"

	"github.com/GlebBodunov/uvm-variant-3/src/assembler"
)

const valueBits = 32

var csvHeader = []string{"address", "value"}

// ParseAddress parses a decimal address within the UVM memory range.
func ParseAddress(text string) (uint32, error) {
	value, err := strconv.ParseUint(text, 10, assembler.AddressBits)
	if err != nil {
		return 0, fmt.Errorf("недопустимый адрес %q", text)
	}
	return uint32(value), nil
}

// ReadCSV reads initial memory cells from an address,value CSV stream.
func ReadCSV(input io.Reader) (Memory, error) {
	reader := csv.NewReader(input)
	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("заголовок CSV: %w", err)
	}
	if !slices.Equal(header, csvHeader) {
		return nil, fmt.Errorf("ожидается заголовок CSV address,value")
	}
	memory := make(Memory)
	for {
		record, err := reader.Read()
		if err == io.EOF {
			return memory, nil
		}
		if err != nil {
			return nil, err
		}
		address, err := ParseAddress(record[0])
		if err != nil {
			return nil, err
		}
		if _, exists := memory[address]; exists {
			return nil, fmt.Errorf("адрес %d указан в CSV повторно", address)
		}
		value, err := strconv.ParseInt(record[1], 10, valueBits)
		if err != nil {
			return nil, fmt.Errorf("недопустимое значение по адресу %d: %q", address, record[1])
		}
		memory[address] = int32(value)
	}
}

// WriteCSV writes an inclusive address range with address and value columns.
func (memory Memory) WriteCSV(output io.Writer, start, end uint32) error {
	if start > end || end > maxAddress {
		return fmt.Errorf("недопустимый диапазон адресов: %d–%d", start, end)
	}
	writer := csv.NewWriter(output)
	if err := writer.Write(csvHeader); err != nil {
		return err
	}
	for address := start; address <= end; address++ {
		record := []string{
			strconv.FormatUint(uint64(address), 10),
			strconv.FormatInt(int64(memory[address]), 10),
		}
		if err := writer.Write(record); err != nil {
			return err
		}
	}
	writer.Flush()
	return writer.Error()
}
