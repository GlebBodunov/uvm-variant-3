// Package assembler translates UVM assembly text into instruction fields.
package assembler

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	opLoad       = 11
	opRead       = 9
	opWrite      = 0
	opSign       = 8
	constantBits = 10
	addressBits  = 27
	noOperand    = 0
)

// Instruction holds opcode A and optional operand B from the specification.
type Instruction struct {
	A uint32
	B *uint32
}

type operation struct {
	opcode uint32
	bits   int
}

var operations = map[string]operation{
	"load":  {opLoad, constantBits},
	"read":  {opRead, noOperand},
	"write": {opWrite, addressBits},
	"sgn":   {opSign, addressBits},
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
	op, found := operations[strings.ToLower(mnemonic)]
	if !found {
		return Instruction{}, fmt.Errorf("неизвестная команда %q", mnemonic)
	}
	instruction := Instruction{A: op.opcode}
	want := 1
	if op.bits == noOperand {
		want = 0
	}
	if len(operands) != want {
		return Instruction{}, fmt.Errorf("%s: ожидается операндов: %d", mnemonic, want)
	}
	if op.bits == noOperand {
		return instruction, nil
	}
	value, err := strconv.ParseUint(operands[0], 10, op.bits)
	if err != nil {
		maximum := (uint32(1) << op.bits) - 1
		return Instruction{}, fmt.Errorf("%s: требуется целое число от 0 до %d", mnemonic, maximum)
	}
	operand := uint32(value)
	instruction.B = &operand
	return instruction, nil
}
