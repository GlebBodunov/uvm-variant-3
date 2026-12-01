// Package uvm interprets UVM machine code and stores its data memory.
package uvm

import (
	"fmt"

	"github.com/GlebBodunov/uvm-variant-3/src/assembler"
)

const (
	minAddress      = 0
	maxAddress      = (1 << assembler.AddressBits) - 1
	noTrailingBytes = 0
)

// Memory represents data cells. Addresses without a stored value read as zero.
type Memory map[uint32]int32

type machine struct {
	accumulator int32
	memory      Memory
}

// Execute runs the program in its own instruction memory and returns its data memory.
func Execute(code []byte) (Memory, error) {
	if len(code)%assembler.InstructionSize != noTrailingBytes {
		return nil, fmt.Errorf("размер программы должен быть кратен %d", assembler.InstructionSize)
	}
	vm := machine{memory: make(Memory)}
	for offset := 0; offset < len(code); offset += assembler.InstructionSize {
		word := [assembler.InstructionSize]byte(code[offset : offset+assembler.InstructionSize])
		instruction, err := assembler.Decode(word)
		if err != nil {
			return nil, fmt.Errorf("смещение %d: %w", offset, err)
		}
		if err := vm.step(instruction); err != nil {
			return nil, fmt.Errorf("смещение %d: %w", offset, err)
		}
	}
	return vm.memory, nil
}

func (vm *machine) step(instruction assembler.Instruction) error {
	switch instruction.A {
	case assembler.OpLoad:
		vm.accumulator = int32(*instruction.B)
	case assembler.OpRead:
		if vm.accumulator < minAddress || vm.accumulator > maxAddress {
			return fmt.Errorf("недопустимый адрес в аккумуляторе: %d", vm.accumulator)
		}
		vm.accumulator = vm.memory[uint32(vm.accumulator)]
	case assembler.OpWrite:
		vm.memory[*instruction.B] = vm.accumulator
	default:
		return fmt.Errorf("операция %d пока не реализована", instruction.A)
	}
	return nil
}
