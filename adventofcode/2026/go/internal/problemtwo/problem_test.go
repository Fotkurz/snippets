package problemtwo_test

import (
	"io"
	"log"
	"os"
	"testing"

	"adventofcode2026/internal/problemtwo"
)

func Test_Problem(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		fromFile bool
		want     int
	}{
		{
			"example roygbv",
			"roygbv",
			false,
			11,
		},
		{
			"example vbgyor",
			"vbgyor",
			false,
			30,
		},
		{
			"example vvvvvv",
			"vvvvvv",
			false,
			35,
		},
		{
			"real input",
			"realinput.txt",
			true,
			3529,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.fromFile {
				f, err := os.OpenFile(tt.input, os.O_RDONLY, os.ModeAppend)
				if err != nil {
					t.Errorf("failed to read input from file, file: %s, err: %s", tt.input, err)
					return
				}
				defer f.Close()
				data, _ := io.ReadAll(f)
				tt.input = string(data)
				println(tt.input)
			}

			got, err := problemtwo.Execute(tt.input)
			if err != nil {
				log.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("Expected=(%v), but got=(%v)", tt.want, got)
			}
		})
	}
}
