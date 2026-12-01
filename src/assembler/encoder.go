package assembler

import (
	"encoding/binary"
	"fmt"
)

const (
	// InstructionSize is the size of one instruction in bytes.
	InstructionSize = 4
	operandShift    = 4
	opcodeMask      = (1 << operandShift) - 1
	clearBits       = 0
)

// Encode packs instructions returned by Parse into little-endian machine code.
func Encode(program []Instruction) []byte {
	code := make([]byte, 0, len(program)*InstructionSize)
	for _, instruction := range program {
		word := instruction.A
		if instruction.B != nil {
			word |= *instruction.B << operandShift
		}
		code = binary.LittleEndian.AppendUint32(code, word)
	}
	return code
}

// Decode converts one machine word to instruction fields and validates unused bits.
func Decode(code [InstructionSize]byte) (Instruction, error) {
	word := binary.LittleEndian.Uint32(code[:])
	opcode := word & opcodeMask
	bits, found := operandWidths[opcode]
	if !found {
		return Instruction{}, fmt.Errorf("неизвестный код операции %d", opcode)
	}
	if word>>(operandShift+bits) != clearBits {
		return Instruction{}, fmt.Errorf("зарезервированные биты должны быть нулевыми: 0x%08X", word)
	}
	instruction := Instruction{A: opcode}
	if bits != noOperand {
		operand := word >> operandShift
		instruction.B = &operand
	}
	return instruction, nil
}
