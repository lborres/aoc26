package locksmith

import (
	"reflect"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []Instruction
	}{
		{
			name:  "should parse sample",
			input: InputSample,
			want: []Instruction{
				{Turn: "L", Steps: 68},
				{Turn: "L", Steps: 30},
				{Turn: "R", Steps: 48},
				{Turn: "L", Steps: 5},
				{Turn: "R", Steps: 60},
				{Turn: "L", Steps: 55},
				{Turn: "L", Steps: 1},
				{Turn: "L", Steps: 99},
				{Turn: "R", Steps: 14},
				{Turn: "L", Steps: 82},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := parse(test.input)

			if err != nil {
				t.Fatalf("unexpected error when parsing")
			}

			if !reflect.DeepEqual(got, test.want) {
				t.Fatalf("wanted %v, got %v", test.want, got)
			}

		})
	}
}

func TestTraverse(t *testing.T) {
	tests := []struct {
		name    string
		current int
		input   Instruction
		want    int
	}{
		{
			name:    "L steps from start",
			current: 50,
			input:   Instruction{Turn: "L", Steps: 42},
			want:    8,
		},
		{
			name:    "R steps from start",
			current: 50,
			input:   Instruction{Turn: "R", Steps: 42},
			want:    92,
		},
		{
			name:    "R passing zero",
			current: 90,
			input:   Instruction{Turn: "R", Steps: 37},
			want:    27,
		},
		{
			name:    "L passing zero",
			current: 10,
			input:   Instruction{Turn: "L", Steps: 37},
			want:    73,
		},
		{
			name:    "large steps",
			current: 10,
			input:   Instruction{Turn: "L", Steps: 897},
			want:    13,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := traverse(test.input, test.current)

			if got != test.want {
				t.Errorf("wanted %d got %d", test.want, got)
			}

		})
	}
}

func TestUnlock(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{
			name:  "should unlock sample",
			input: InputSample,
			want:  3,
		},
		{
			name:  "should unlock actual part 01",
			input: InputActual,
			want:  1029,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := Unlock(test.input)

			if got != test.want {
				t.Errorf("wanted %d, got %d", test.want, got)
			}
		})
	}
}
