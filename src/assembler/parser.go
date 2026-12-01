// Package assembler translates UVM assembly text into instruction fields.
package assembler

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	// OpLoad loads the immediate operand into the accumulator.
	OpLoad = 11
	// OpRead reads memory at the address in the accumulator.
	OpRead = 9
	// OpWrite stores the accumulator at the operand address.
	OpWrite = 0
	// OpSign computes the sign of a value in memory.
	OpSign = 8
	// AddressBits is the width of a UVM data address.
	AddressBits  = 27
	constantBits = 10
	noOperand    = 0
)

// Instruction holds opcode A and optional operand B from the specification.
type Instruction struct {
	A uint32
	B *uint32
}

var opcodes = map[string]uint32{
	"load":  OpLoad,
	"read":  OpRead,
	"write": OpWrite,
	"sgn":   OpSign,
}

var operandWidths = map[uint32]int{
	OpLoad:  constantBits,
	OpRead:  noOperand,
	OpWrite: AddressBits,
	OpSign:  AddressBits,
}

// String formats fields in the same form as the specification examples.
func (instruction Instruction) String() string {
	if instruction.B == nil {
		return fmt.Sprintf("A=%d", instruction.A)
	}
	return fmt.Sprintf("A=%d, B=%d", instruction.A, *instruction.B)
}

// Parse translates a program and reports the line number of invalid input.
func Parse(source string) ([]Instruction, error) {
	var program []Instruction
	for index, line := range strings.Split(source, "\n") {
		code, _, _ := strings.Cut(line, ";")
		if strings.TrimSpace(code) == "" {
			continue
		}
		words := strings.Fields(code)
		instruction, err := parseInstruction(words[0], words[1:])
		if err != nil {
			return nil, fmt.Errorf("строка %d: %w", index+1, err)
		}
		program = append(program, instruction)
	}
	return program, nil
}

func parseInstruction(mnemonic string, operands []string) (Instruction, error) {
	opcode, found := opcodes[strings.ToLower(mnemonic)]
	if !found {
		return Instruction{}, fmt.Errorf("неизвестная команда %q", mnemonic)
	}
	bits := operandWidths[opcode]
	instruction := Instruction{A: opcode}
	want := 1
	if bits == noOperand {
		want = 0
	}
	if len(operands) != want {
		return Instruction{}, fmt.Errorf("%s: ожидается операндов: %d", mnemonic, want)
	}
	if bits == noOperand {
		return instruction, nil
	}
	value, err := strconv.ParseUint(operands[0], 10, bits)
	if err != nil {
		maximum := (uint32(1) << bits) - 1
		return Instruction{}, fmt.Errorf("%s: требуется целое число от 0 до %d", mnemonic, maximum)
	}
	operand := uint32(value)
	instruction.B = &operand
	return instruction, nil
}
