package engine

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net"
	"os/exec"
	"strconv"
	"sync"
	"syscall"
	"time"
)

// CheckPortAvailable checks if a TCP host:port can be bound locally without conflict.
func CheckPortAvailable(host string, port int) error {
	if port <= 0 || port > 65535 {
		return fmt.Errorf("无效端口号: %d", port)
	}
	if host == "" {
		host = "127.0.0.1"
	}
	addr := net.JoinHostPort(host, strconv.Itoa(port))
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("本地端口 %s 已被占用或无法监听: %w", addr, err)
	}
	_ = ln.Close()
	return nil
}

// AllocateFreeLocalPort picks an ephemeral free loopback port on 127.0.0.1.
func AllocateFreeLocalPort() (int, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port, nil
}

// ManagedProcess wraps a single spawned gost.exe child process tracked strictly by OS handle and PID.
type ManagedProcess struct {
	mu        sync.Mutex
	cmd       *exec.Cmd
	pid       int
	startedAt time.Time
	running   bool
	stopping  bool
	doneCh    chan error
	lastErr   string
}

// StartProcess launches a gost.exe subprocess with CREATE_NO_WINDOW and streams stdout/stderr lines to onLine.
func StartProcess(exePath string, args []string, onLine func(line string), onExit func(pid int, exitErr error, unexpected bool)) (*ManagedProcess, error) {
	cmd := exec.Command(exePath, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: 0x08000000, // CREATE_NO_WINDOW prevents console window flash on Windows
	}

	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("attach stdout pipe failed: %w", err)
	}
	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		return nil, fmt.Errorf("attach stderr pipe failed: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("启动 GOST 子进程失败: %w", err)
	}

	mp := &ManagedProcess{
		cmd:       cmd,
		pid:       cmd.Process.Pid,
		startedAt: time.Now(),
		running:   true,
		doneCh:    make(chan error, 1),
	}

	var pipeWg sync.WaitGroup
	streamReader := func(r io.Reader) {
		defer pipeWg.Done()
		scanner := bufio.NewScanner(r)
		buf := make([]byte, 0, 64*1024)
		scanner.Buffer(buf, 512*1024)
		for scanner.Scan() {
			line := scanner.Text()
			if onLine != nil {
				onLine(line)
			}
		}
	}

	pipeWg.Add(2)
	go streamReader(stdoutPipe)
	go streamReader(stderrPipe)

	go func() {
		pipeWg.Wait()
		waitErr := cmd.Wait()

		mp.mu.Lock()
		mp.running = false
		unexpected := !mp.stopping
		if waitErr != nil && unexpected {
			mp.lastErr = waitErr.Error()
		}
		pid := mp.pid
		mp.mu.Unlock()

		mp.doneCh <- waitErr
		close(mp.doneCh)

		if onExit != nil {
			onExit(pid, waitErr, unexpected)
		}
	}()

	return mp, nil
}

// Stop terminates ONLY this specific child process via its OS Process handle (never global taskkill).
func (mp *ManagedProcess) Stop(timeout time.Duration) error {
	if mp == nil {
		return nil
	}
	mp.mu.Lock()
	if !mp.running || mp.cmd == nil || mp.cmd.Process == nil {
		mp.mu.Unlock()
		return nil
	}
	mp.stopping = true
	proc := mp.cmd.Process
	mp.mu.Unlock()

	if err := proc.Kill(); err != nil && !errors.Is(err, syscall.EINVAL) {
		// Process may have already exited
		_ = err
	}

	if timeout <= 0 {
		timeout = 4 * time.Second
	}

	select {
	case <-mp.doneCh:
		return nil
	case <-time.After(timeout):
		return errors.New("等待 GOST 子进程退出超时")
	}
}

func (mp *ManagedProcess) IsRunning() bool {
	if mp == nil {
		return false
	}
	mp.mu.Lock()
	defer mp.mu.Unlock()
	return mp.running
}

func (mp *ManagedProcess) PID() int {
	if mp == nil {
		return 0
	}
	mp.mu.Lock()
	defer mp.mu.Unlock()
	return mp.pid
}

func (mp *ManagedProcess) StartedAt() time.Time {
	if mp == nil {
		return time.Time{}
	}
	mp.mu.Lock()
	defer mp.mu.Unlock()
	return mp.startedAt
}
