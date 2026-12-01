package tests

import (
	"os"
	"strings"
	"testing"

	"github.com/GlebBodunov/uvm-variant-3/src/assembler"
	"github.com/GlebBodunov/uvm-variant-3/src/uvm"
)

func TestCopyArray(t *testing.T) {
	source, err := os.ReadFile("copy_array.asm")
	if err != nil {
		t.Fatal(err)
	}
	program, err := assembler.Parse(string(source))
	if err != nil {
		t.Fatal(err)
	}
	memory, err := uvm.Execute(assembler.Encode(program))
	if err != nil {
		t.Fatal(err)
	}
	checkDump(t, memory, 100, 102, "address,value\n100,13\n101,0\n102,810\n")
	checkDump(t, memory, 200, 202, "address,value\n200,13\n201,0\n202,810\n")
}

func checkDump(t *testing.T, memory uvm.Memory, start, end uint32, want string) {
	t.Helper()
	var dump strings.Builder
	if err := memory.WriteCSV(&dump, start, end); err != nil {
		t.Fatal(err)
	}
	if got := dump.String(); got != want {
		t.Errorf("дамп %q, ожидался %q", got, want)
	}
}

func TestInvalidMachineCode(t *testing.T) {
	cases := map[string][]byte{
		"неполная команда":    {0x09},
		"неизвестная команда": {0x0F, 0x00, 0x00, 0x00},
		"ненулевой резерв":    {0x19, 0x00, 0x00, 0x00},
	}
	for name, code := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := uvm.Execute(code); err == nil {
				t.Fatal("ожидалась ошибка машинного кода")
			}
		})
	}
}
