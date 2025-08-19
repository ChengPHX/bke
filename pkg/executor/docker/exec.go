package docker

import (
	"bytes"
	"context"
	"io"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/pkg/stdcopy"
)

type ExecResult struct {
	StdOut   string
	StdErr   string
	ExitCode int
}

func (c *Client) Exec(containerID string, command []string) (ExecResult, error) {

	var execResult ExecResult
	ctx, cancel := context.WithCancel(c.ctx)
	defer cancel()
	options := container.ExecOptions{
		AttachStderr: true,
		AttachStdout: true,
		Cmd:          command,
	}
	idResponse, err := c.Client.ContainerExecCreate(ctx, containerID, options)
	if err != nil {
		return execResult, err
	}

	resp, err := c.Client.ContainerExecAttach(ctx, idResponse.ID, container.ExecAttachOptions{})
	if err != nil {
		return execResult, err
	}
	defer resp.Close()

	// Create buffers to capture stdout and stderr
	var outBuf, errBuf bytes.Buffer
	outputDone := make(chan error)

	go func() {
		// Use stdcopy to copy the output from the exec response to the buffers
		_, err = stdcopy.StdCopy(&outBuf, &errBuf, resp.Reader)
		outputDone <- err
	}()
	// Wait for the output to finish or context to be done
	select {
	case err = <-outputDone:
		if err != nil {
			return execResult, err
		}
		break

	case <-ctx.Done():
		return execResult, ctx.Err()
	}

	stdout, err := io.ReadAll(&outBuf)
	if err != nil {
		return execResult, err
	}
	stderr, err := io.ReadAll(&errBuf)
	if err != nil {
		return execResult, err
	}

	res, err := c.Client.ContainerExecInspect(ctx, idResponse.ID)
	if err != nil {
		return execResult, err
	}
	// Populate the ExecResult with the output and exit code
	execResult = ExecResult{
		StdOut:   string(stdout),
		StdErr:   string(stderr),
		ExitCode: res.ExitCode,
	}
	return execResult, nil
}
