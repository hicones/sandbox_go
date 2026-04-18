package executor

import (
	"context"
	"testing"
	"time"

	"github.com/hicones/sandbox-go/internal/models"
)

func TestDockerExecutor_Execute(t *testing.T) {
	// Skip if not running in an environment with Docker
	// (Actually, we'll try to run it. If it fails, we know why)
	
	exec, err := NewDockerExecutor()
	if err != nil {
		t.Skip("Docker not available:", err)
	}

	tests := []struct {
		name     string
		lang     models.Language
		code     string
		wantOut  string
		wantErr  string
		status   models.JobStatus
	}{
		{
			name:    "Python Hello World",
			lang:    models.Python,
			code:    "print('hello world')",
			wantOut: "hello world\n",
			status:  models.Completed,
		},
		{
			name:    "Node.js Hello World",
			lang:    models.JavaScript,
			code:    "console.log('hello world')",
			wantOut: "hello world\n",
			status:  models.Completed,
		},
		{
			name:    "Go Hello World",
			lang:    models.Go,
			code:    "package main\nimport \"fmt\"\nfunc main() { fmt.Println(\"hello world\") }",
			wantOut: "hello world\n",
			status:  models.Completed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()

			job := &models.Job{
				Language: tt.lang,
				Code:     tt.code,
			}

			result, err := exec.Execute(ctx, job)
			if err != nil {
				t.Fatalf("Execute failed: %v", err)
			}

			if result.Status != tt.status {
				t.Errorf("got status %v, want %v", result.Status, tt.status)
			}

			if result.Output != tt.wantOut {
				t.Errorf("got output %q, want %q", result.Output, tt.wantOut)
			}
		})
	}
}
