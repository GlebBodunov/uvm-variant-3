package tests

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/GlebBodunov/uvm-variant-3/src/assembler"
	"github.com/GlebBodunov/uvm-variant-3/src/uvm"
)

func TestSignVectors(t *testing.T) {
	cases := []struct {
		name       string
		start, end uint32
		want       string
	}{
		{"mixed", 300, 305, "address,value\n300,-1\n301,0\n302,1\n303,-1\n304,1\n305,0\n"},
		{"limits", 0, 5, "address,value\n0,0\n1,-1\n2,1\n3,0\n4,-1\n5,1\n"},
		{"nonzero", 1018, 1023, "address,value\n1018,1\n1019,1\n1020,-1\n1021,1\n1022,-1\n1023,-1\n"},
	}
	for _, sample := range cases {
		t.Run(sample.name, func(t *testing.T) {
			memory := executeVector(t, sample.name)
			checkDump(t, memory, sample.start, sample.end, sample.want)
		})
	}
}

func executeVector(t *testing.T, name string) uvm.Memory {
	t.Helper()
	source, err := os.ReadFile(filepath.Join("vectors", name+".asm"))
	if err != nil {
		t.Fatal(err)
	}
	program, err := assembler.Parse(string(source))
	if err != nil {
		t.Fatal(err)
	}
	input, err := os.Open(filepath.Join("data", "vector_"+name+".csv"))
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	initial, err := uvm.ReadCSV(input)
	if err != nil {
		t.Fatal(err)
	}
	memory, err := uvm.ExecuteWithMemory(assembler.Encode(program), initial)
	if err != nil {
		t.Fatal(err)
	}
	return memory
}
