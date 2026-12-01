package tests

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/GlebBodunov/uvm-variant-3/src/assembler"
)

func TestSpecificationFields(t *testing.T) {
	source, err := os.ReadFile("specification.asm")
	if err != nil {
		t.Fatal(err)
	}
	program, err := assembler.Parse(string(source))
	if err != nil {
		t.Fatal(err)
	}
	got := make([]string, 0, len(program))
	for _, instruction := range program {
		got = append(got, instruction.String())
	}
	want := []string{"A=11, B=810", "A=9", "A=0, B=536", "A=8, B=731"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("поля %v, ожидались %v", got, want)
	}
}

func TestSyntax(t *testing.T) {
	program, err := assembler.Parse("\r\n\tLoAd\t1023 ; верхняя граница\r\n")
	if err != nil {
		t.Fatal(err)
	}
	want := "A=11, B=1023"
	if got := program[0].String(); got != want {
		t.Fatalf("поля %q, ожидались %q", got, want)
	}
}

func TestInvalidInstructions(t *testing.T) {
	cases := []string{"load", "read 2", "write -1", "sgn 134217728", "load 1024", "halt"}
	for _, input := range cases {
		t.Run(input, func(t *testing.T) {
			_, err := assembler.Parse("; комментарий\n" + input)
			if err == nil || !strings.Contains(err.Error(), "строка 2:") {
				t.Fatalf("ожидалась ошибка второй строки, получено %v", err)
			}
		})
	}
}
