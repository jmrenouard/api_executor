//go:build windows

package jobs

import (
	"errors"
	"strings"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const statusStillActive = 259

type capturedProcess struct {
	pid    uint32
	handle windows.Handle
	exe    string
}

type childProcessSnapshot struct {
	processes []capturedProcess
}

func snapshotDescendantProcesses(rootPID uint32, exeName string) (*childProcessSnapshot, error) {
	snapHandle, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil, err
	}
	defer func() { _ = windows.CloseHandle(snapHandle) }()

	var entry windows.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))

	if err := windows.Process32First(snapHandle, &entry); err != nil {
		return nil, err
	}

	childrenByParent := make(map[uint32][]windows.ProcessEntry32)
	for {
		childrenByParent[entry.ParentProcessID] = append(childrenByParent[entry.ParentProcessID], entry)
		if err := windows.Process32Next(snapHandle, &entry); err != nil {
			break
		}
	}

	result := &childProcessSnapshot{}
	visited := map[uint32]bool{rootPID: true}
	queue := []uint32{rootPID}

	for len(queue) > 0 {
		parent := queue[0]
		queue = queue[1:]

		for _, child := range childrenByParent[parent] {
			if visited[child.ProcessID] {
				continue
			}
			visited[child.ProcessID] = true
			queue = append(queue, child.ProcessID)

			exe := windows.UTF16ToString(child.ExeFile[:])
			if strings.EqualFold(exe, exeName) {
				h, openErr := windows.OpenProcess(
					windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.PROCESS_TERMINATE,
					false,
					child.ProcessID,
				)
				if openErr != nil {
					h = 0
				}
				result.processes = append(result.processes, capturedProcess{
					pid:    child.ProcessID,
					handle: h,
					exe:    exe,
				})
			}
		}
	}

	return result, nil
}

func (s *childProcessSnapshot) Count() int {
	if s == nil {
		return 0
	}
	return len(s.processes)
}

func isCapturedProcessAlive(p capturedProcess) bool {
	if p.handle != 0 {
		var code uint32
		if err := windows.GetExitCodeProcess(p.handle, &code); err == nil {
			return code == statusStillActive
		}
	}

	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, p.pid)
	if err != nil {
		if errors.Is(err, windows.ERROR_INVALID_PARAMETER) {
			return false
		}
		return true
	}
	defer func() { _ = windows.CloseHandle(h) }()

	var code uint32
	if err := windows.GetExitCodeProcess(h, &code); err == nil {
		return code == statusStillActive
	}
	return true
}

func (s *childProcessSnapshot) Close() {
	if s == nil {
		return
	}
	for i := range s.processes {
		if s.processes[i].handle != 0 {
			_ = windows.CloseHandle(s.processes[i].handle)
			s.processes[i].handle = 0
		}
	}
}

func (s *childProcessSnapshot) WaitExitedAndVerify(t *testing.T, timeout time.Duration) {
	t.Helper()
	if s == nil || len(s.processes) == 0 {
		return
	}

	defer s.Close()

	deadline := time.Now().Add(timeout)
	var alive []capturedProcess
	for {
		alive = alive[:0]
		for _, p := range s.processes {
			if isCapturedProcessAlive(p) {
				alive = append(alive, p)
			}
		}
		if len(alive) == 0 || !time.Now().Before(deadline) {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	for _, p := range alive {
		t.Errorf("ORPHAN PROCESS DETECTED on Windows: child process %s (PID %d) still running", p.exe, p.pid)
		if p.handle != 0 {
			_ = windows.TerminateProcess(p.handle, 1)
		} else if h, err := windows.OpenProcess(windows.PROCESS_TERMINATE, false, p.pid); err == nil {
			_ = windows.TerminateProcess(h, 1)
			_ = windows.CloseHandle(h)
		}
	}
}
