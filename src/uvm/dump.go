package uvm

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
)

// WriteCSV writes an inclusive address range with address and value columns.
func (memory Memory) WriteCSV(output io.Writer, start, end uint32) error {
	if start > end || end > maxAddress {
		return fmt.Errorf("недопустимый диапазон адресов: %d–%d", start, end)
	}
	writer := csv.NewWriter(output)
	if err := writer.Write([]string{"address", "value"}); err != nil {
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
