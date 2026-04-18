package executor

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
	"github.com/docker/docker/pkg/stdcopy"
	"github.com/google/uuid"
	"github.com/hicones/sandbox-go/internal/models"
)

type DockerExecutor struct {
	cli *client.Client
}

func NewDockerExecutor() (*DockerExecutor, error) {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, err
	}
	return &DockerExecutor{cli: cli}, nil
}

func (e *DockerExecutor) Execute(ctx context.Context, job *models.Job) (*Result, error) {
	startTime := time.Now()

	image := getImageForLanguage(job.Language)
	containerName := fmt.Sprintf("sandbox-%s-%s", job.Language, uuid.New().String())

	// Resource limits and isolation
	hostConfig := &container.HostConfig{
		Resources: container.Resources{
			Memory:    128 * 1024 * 1024, // 128MB
			NanoCPUs:  500000000,         // 0.5 CPU
			PidsLimit: toInt64Ptr(20),
			BlkioWeight: 100,             // Lower disk I/O weight
		},
		NetworkMode:    "none",
		ReadonlyRootfs: true,
		AutoRemove:     true,
		SecurityOpt:    []string{"no-new-privileges:true"},
		CapDrop:        []string{"ALL"},
		Tmpfs: map[string]string{
			"/tmp": "rw,nosuid,size=64m,mode=1777,uid=1000,gid=1000",
		},
		Runtime: os.Getenv("DOCKER_RUNTIME"), // Allow gVisor/runsc override
	}

	config := &container.Config{
		Image:        image,
		User:         "1000:1000",
		AttachStdin:  true,
		AttachStdout: true,
		AttachStderr: true,
		OpenStdin:    true,
		StdinOnce:    true,
		Tty:          false,
	}

	// For Go, we use a heredoc to write the file and then run it
	if job.Language == models.Go {
		config.Cmd = []string{"sh", "-c", fmt.Sprintf("cat << 'EOF' > /tmp/main.go\n%s\nEOF\ngo run /tmp/main.go", job.Code)}
		config.WorkingDir = "/tmp"
		config.Env = append(config.Env, "TMPDIR=/tmp", "GOTMPDIR=/tmp", "GOCACHE=/tmp/.cache")
	}

	// Create container
	resp, err := e.cli.ContainerCreate(ctx, config, hostConfig, nil, nil, containerName)
	if err != nil {
		return nil, fmt.Errorf("failed to create container: %w", err)
	}

	// Attach
	attachResp, err := e.cli.ContainerAttach(ctx, resp.ID, container.AttachOptions{
		Stream: true,
		Stdin:  true,
		Stdout: true,
		Stderr: true,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to attach: %w", err)
	}
	defer attachResp.Close()

	if err := e.cli.ContainerStart(ctx, resp.ID, container.StartOptions{}); err != nil {
		return nil, fmt.Errorf("failed to start: %w", err)
	}

	// Send code via stdin for ALL languages
	go func() {
		defer attachResp.CloseWrite()
		_, _ = io.WriteString(attachResp.Conn, job.Code)
	}()

	statusCh, errCh := e.cli.ContainerWait(ctx, resp.ID, container.WaitConditionNotRunning)

	var outputBuf, errorBuf bytes.Buffer
	doneCh := make(chan struct{})
	go func() {
		_, _ = stdcopy.StdCopy(&outputBuf, &errorBuf, attachResp.Reader)
		close(doneCh)
	}()

	select {
	case err := <-errCh:
		if err != nil {
			return nil, err
		}
	case <-statusCh:
	case <-ctx.Done():
		_ = e.cli.ContainerKill(context.Background(), resp.ID, "SIGKILL")
		return &Result{Status: models.Timeout, Error: "timeout", Duration: time.Since(startTime).Seconds()}, nil
	}

	<-doneCh

	return &Result{
		Output:   outputBuf.String(),
		Error:    errorBuf.String(),
		Duration: time.Since(startTime).Seconds(),
		Status:   models.Completed,
	}, nil
}

func getImageForLanguage(lang models.Language) string {
	switch lang {
	case models.Go:
		return "sandbox-go"
	case models.Python:
		return "sandbox-python"
	case models.JavaScript:
		return "sandbox-node"
	default:
		return "alpine"
	}
}

func toInt64Ptr(i int64) *int64 {
	return &i
}
