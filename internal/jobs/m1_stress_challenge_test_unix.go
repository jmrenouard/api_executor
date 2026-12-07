//go:build !windows

package jobs

import (
	"testing"
	"time"
)

type childProcessSnapshot struct{}

func snapshotDescendantProcesses(rootPID uint32, exeName string) (*childProcessSnapshot, error) {
	return &childProcessSnapshot{}, nil
}

func (s *childProcessSnapshot) Count() int {
	return 0
}

func (s *childProcessSnapshot) Close() {}

func (s *childProcessSnapshot) WaitExitedAndVerify(t *testing.T, timeout time.Duration) {
	t.Helper()
}
