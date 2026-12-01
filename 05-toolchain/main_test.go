package main

import (
	"reflect"
	"testing"
)

func TestSum(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		wantTotal   int
		wantInvalid []string
	}{
		{"empty", nil, 0, nil},
		{"numbers", []string{"1", "2", "3"}, 6, nil},
		{"negatives", []string{"10", "-4"}, 6, nil},
		{"mixed", []string{"5", "abc", "5"}, 10, []string{"abc"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			total, invalid := Sum(tt.args)
			if total != tt.wantTotal {
				t.Errorf("total = %d, want %d", total, tt.wantTotal)
			}
			if !reflect.DeepEqual(invalid, tt.wantInvalid) {
				t.Errorf("invalid = %v, want %v", invalid, tt.wantInvalid)
			}
		})
	}
}

func BenchmarkSum(b *testing.B) {
	args := []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10"}
	for i := 0; i < b.N; i++ {
		Sum(args)
	}
}
