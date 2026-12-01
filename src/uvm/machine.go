// Package uvm interprets UVM machine code and stores its data memory.
package uvm

import (
	"fmt"
	"maps"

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
	return ExecuteWithMemory(code, nil)
}

// ExecuteWithMemory runs the program on a copy of the supplied initial data.
func ExecuteWithMemory(code []byte, initial Memory) (Memory, error) {
	if len(code)%assembler.InstructionSize != noTrailingBytes {
		return nil, fmt.Errorf("размер программы должен быть кратен %d", assembler.InstructionSize)
	}
	vm := machine{memory: make(Memory)}
	maps.Copy(vm.memory, initial)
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
	case assembler.OpRead, assembler.OpSign:
		return vm.useAccumulatorAddress(instruction)
	case assembler.OpWrite:
		vm.memory[*instruction.B] = vm.accumulator
	default:
		return fmt.Errorf("неизвестный код операции %d", instruction.A)
	}
	return nil
}

func (vm *machine) useAccumulatorAddress(instruction assembler.Instruction) error {
	if vm.accumulator < minAddress || vm.accumulator > maxAddress {
		return fmt.Errorf("недопустимый адрес в аккумуляторе: %d", vm.accumulator)
	}
	address := uint32(vm.accumulator)
	if instruction.A == assembler.OpRead {
		vm.accumulator = vm.memory[address]
	} else {
		vm.memory[address] = sign(vm.memory[*instruction.B])
	}
	return nil
}

func sign(value int32) int32 {
	const zero = 0
	switch {
	case value < zero:
		return -1
	case value > zero:
		return 1
	default:
		return zero
	}
}
