package assembler

import "encoding/binary"

const (
	// InstructionSize is the size of one instruction in bytes.
	InstructionSize = 4
	operandShift    = 4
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
