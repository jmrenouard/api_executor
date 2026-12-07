//go:build windows

package core

import (
	"errors"
	"os/exec"
	"strconv"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

type winJobState struct {
	mu        sync.Mutex
	job       windows.Handle
	assigned  bool
	cancelled bool
	closed    bool
}

var (
	cmdJobStatesMu sync.Mutex
	cmdJobStates   = make(map[*exec.Cmd]*winJobState)
)

func registerJobState(cmd *exec.Cmd, state *winJobState) {
	cmdJobStatesMu.Lock()
	cmdJobStates[cmd] = state
	cmdJobStatesMu.Unlock()
}

func lookupJobState(cmd *exec.Cmd) *winJobState {
	cmdJobStatesMu.Lock()
	state := cmdJobStates[cmd]
	cmdJobStatesMu.Unlock()
	return state
}

func unregisterJobState(cmd *exec.Cmd) {
	cmdJobStatesMu.Lock()
	delete(cmdJobStates, cmd)
	cmdJobStatesMu.Unlock()
}

func assignProcessToJob(job windows.Handle, pid int) bool {
	if job == 0 || pid <= 0 {
		return false
	}
	procHandle, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(pid))
	if err != nil {
		return false
	}
	defer func() { _ = windows.CloseHandle(procHandle) }()
	return windows.AssignProcessToJobObject(job, procHandle) == nil
}

// RunCommandWithProcessGroup executes cmd bound to a Windows Job Object configured with
// JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE so cancellation kills the full process tree synchronously.
// If Job Object creation or configuration fails, it falls back cleanly to cmd.Run().
func RunCommandWithProcessGroup(cmd *exec.Cmd) error {
	if cmd == nil {
		return errors.New("nil exec.Cmd")
	}

	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return cmd.Run()
	}

	info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{
		BasicLimitInformation: windows.JOBOBJECT_BASIC_LIMIT_INFORMATION{
			LimitFlags: windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE,
		},
	}
	if _, err := windows.SetInformationJobObject(
		job,
		windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&info)),
		uint32(unsafe.Sizeof(info)),
	); err != nil {
		_ = windows.CloseHandle(job)
		return cmd.Run()
	}

	state := &winJobState{job: job}
	registerJobState(cmd, state)
	defer func() {
		unregisterJobState(cmd)
		state.mu.Lock()
		if !state.closed && state.job != 0 {
			_ = windows.CloseHandle(state.job)
			state.job = 0
			state.closed = true
		}
		state.mu.Unlock()
	}()

	if err := cmd.Start(); err != nil {
		return err
	}

	state.mu.Lock()
	if state.cancelled {
		if !state.closed && state.job != 0 {
			_ = windows.CloseHandle(state.job)
			state.job = 0
			state.closed = true
		}
		if !state.assigned && cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
		state.mu.Unlock()
		return cmd.Wait()
	}
	if state.job != 0 && cmd.Process != nil {
		if assignProcessToJob(state.job, cmd.Process.Pid) {
			state.assigned = true
		}
	}
	state.mu.Unlock()

	return cmd.Wait()
}

// ConfigureCommandProcessGroupAndSandbox configures cmd on Windows to terminate
// child process trees on cancellation and enforces sandbox validation.
func ConfigureCommandProcessGroupAndSandbox(cmd *exec.Cmd, sandbox SandboxConfig) error {
	if err := sandbox.Validate(); err != nil {
		return err
	}

	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}

		if state := lookupJobState(cmd); state != nil {
			state.mu.Lock()
			state.cancelled = true
			if !state.assigned && state.job != 0 && !state.closed {
				if assignProcessToJob(state.job, cmd.Process.Pid) {
					state.assigned = true
				}
			}
			if state.assigned && state.job != 0 && !state.closed {
				termErr := windows.TerminateJobObject(state.job, 1)
				_ = windows.CloseHandle(state.job)
				state.job = 0
				state.closed = true
				state.mu.Unlock()
				if termErr == nil {
					return nil
				}
			} else {
				state.mu.Unlock()
			}
		}

		pid := strconv.Itoa(cmd.Process.Pid)
		// Kill the process and all child processes it spawned (/T /F).
		_ = exec.Command("taskkill", "/T", "/F", "/PID", pid).Run()
		return cmd.Process.Kill()
	}
	return nil
}

// configureCommandProcessGroup configures cmd so that when its context is canceled on timeout,
// the entire child process tree spawned by the command is terminated.
func configureCommandProcessGroup(cmd *exec.Cmd) {
	_ = ConfigureCommandProcessGroupAndSandbox(cmd, DefaultSandboxConfig())
}
