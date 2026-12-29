package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
)

type childProcess struct {
	done chan struct{}
	err  error
}

func start(cmd *exec.Cmd) (*childProcess, error) {
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.WaitDelay = 3 * time.Second
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	child := &childProcess{done: make(chan struct{})}
	go func() {
		child.err = cmd.Wait()
		close(child.done)
	}()
	return child, nil
}

func waitForSocket(ctx context.Context, socket string, core *childProcess) error {
	startup, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()

	for {
		info, err := os.Stat(socket)
		if err == nil && info.Mode()&os.ModeSocket != 0 && info.Mode().Perm() == 0o600 {
			return nil
		}
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("check core socket: %w", err)
		}
		select {
		case <-startup.Done():
			return fmt.Errorf("wait for core socket: %w", startup.Err())
		case <-core.done:
			if core.err != nil {
				return fmt.Errorf("core stopped before creating its socket: %w", core.err)
			}
			return errors.New("core stopped before creating its socket")
		case <-ticker.C:
		}
	}
}

func run(ctx context.Context) error {
	frontend, err := filepath.Abs("decky-plugin")
	if err != nil {
		return err
	}
	vitePath := filepath.Join(frontend, "node_modules", ".bin", "vite")
	if _, err := os.Stat(vitePath); errors.Is(err, os.ErrNotExist) {
		return errors.New("run npm --prefix decky-plugin ci before starting task dev")
	} else if err != nil {
		return err
	}

	runtime, err := os.MkdirTemp("/tmp", "deckmate-dev.")
	if err != nil {
		return err
	}
	defer os.RemoveAll(runtime)
	socket := filepath.Join(runtime, "core.sock")
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	coreCmd := exec.CommandContext(ctx, "build/local/deckmate-core", "-socket", socket, "-supervised")
	coreInput, err := coreCmd.StdinPipe()
	if err != nil {
		return err
	}
	defer coreInput.Close()
	coreCmd.Cancel = coreInput.Close
	core, err := start(coreCmd)
	if err != nil {
		return fmt.Errorf("start DeckMate Core: %w", err)
	}
	defer func() {
		cancel()
		<-core.done
	}()
	if err := waitForSocket(ctx, socket, core); err != nil {
		return err
	}

	viteCmd := exec.CommandContext(ctx, vitePath)
	viteCmd.Dir = frontend
	viteCmd.Env = append(viteCmd.Environ(), "DECKMATE_SOCKET="+socket)
	viteCmd.Stdin = os.Stdin
	viteCmd.Cancel = func() error { return viteCmd.Process.Signal(syscall.SIGTERM) }
	vite, err := start(viteCmd)
	if err != nil {
		return fmt.Errorf("start Vite: %w", err)
	}
	defer func() {
		cancel()
		<-vite.done
	}()

	select {
	case <-ctx.Done():
		return nil
	case <-core.done:
		if core.err != nil {
			return fmt.Errorf("DeckMate Core exited: %w", core.err)
		}
		return errors.New("DeckMate Core exited before Vite")
	case <-vite.done:
		if vite.err != nil {
			return fmt.Errorf("Vite exited: %w", vite.err)
		}
		return nil
	}
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil && ctx.Err() == nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
