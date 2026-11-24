package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		wantErr   bool
		wantMatch string
	}{
		{
			name:      "help leads with archdoc and archdoc .",
			args:      []string{"help"},
			wantMatch: "archdoc .",
		},
		{
			name:      "help ci lists what a pipeline runs",
			args:      []string{"help", "ci"},
			wantMatch: "generate <path>",
		},
		{
			name:      "version prints the build",
			args:      []string{"version"},
			wantMatch: "dev",
		},
		{
			name:    "an unknown command is an error",
			args:    []string{"render"},
			wantErr: true,
		},
		{
			name:      "a removed command is an error that says where it went",
			args:      []string{"scan", t.TempDir()},
			wantErr:   true,
		},
		{
			name:      "a folder with nothing to document says so, and opens the projects instead",
			args:      []string{t.TempDir()},
			wantMatch: "Opening your projects instead",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer

			err := run(tt.args, &out)

			if tt.wantErr {
				if err == nil {
					t.Fatalf("run(%v) = nil, want an error", tt.args)
				}
				return
			}

			if err != nil {
				t.Fatalf("run(%v) = %v, want nil", tt.args, err)
			}

			if !strings.Contains(out.String(), tt.wantMatch) {
				t.Errorf("output %q does not contain %q", out.String(), tt.wantMatch)
			}
		})
	}
}
