package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestBuildArrayOfArraysFromInput(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    [][]bool
		wantErr string
	}{
		{
			name:  "grid",
			input: "#.\n.#\n",
			want:  [][]bool{{true, false}, {false, true}},
		},
		{
			name:  "no final newline",
			input: ".#",
			want:  [][]bool{{false, true}},
		},
		{
			name: "empty file",
		},
		{
			name:    "invalid character",
			input:   "#.\n.x\n",
			wantErr: "invalid char at index: 2 2",
		},
		{
			name:    "scanner error",
			input:   strings.Repeat("#", 70*1024),
			wantErr: "token too long",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "input.txt")
			if err := os.WriteFile(path, []byte(tt.input), 0600); err != nil {
				t.Fatal(err)
			}

			got, err := buildArrayOfArraysFromInput(path)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error = %v, want %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("grid = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestBuildArrayOfArraysFromInputMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.txt")
	if _, err := buildArrayOfArraysFromInput(path); !os.IsNotExist(err) {
		t.Fatalf("error = %v, want file-not-found error", err)
	}
}
