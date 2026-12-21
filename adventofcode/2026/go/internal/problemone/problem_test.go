package problemone_test

import (
	"adventofcode2026/internal/problemone"
	"os"
	"testing"
)

func Test_Problem(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{
			"return 186276",
			"testinput.txt",
			186276,
		},
		{
			"return 76923790",
			"realinput.txt",
			76923790,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, err := os.ReadFile(tt.input)
			if err != nil {
				t.Error(err)
			}

			got, err := problemone.Execute(string(f))
			if got != tt.want {
				t.Errorf("Expected=(%v), but got=(%v)", tt.want, got)
			}
		})
	}
}

func Test_ProblemOnePartTwo(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{
			"return 186276",
			"testinput.txt",
			193050,
		},
		{
			"return 117046800",
			"realinput.txt",
			117046800,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, err := os.ReadFile(tt.input)
			if err != nil {
				t.Error(err)
			}

			got, err := problemone.ExecutePartTwo(string(f))
			if got != tt.want {
				t.Errorf("Expected=(%v), but got=(%v)", tt.want, got)
			}
		})
	}
}
