package helperproc

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
)

// runs counts the launcher's active runs and knows their process groups.
// The sweep holds it while it kills and reaps, and a tool starts only
// while it is held, so no run starts meanwhile and a new tool is always
// known before a sweep can see it.
type runs struct {
	mu     sync.Mutex
	active int
	groups map[int]bool // the process groups of the active runs' tools
	sweep  bool
}

func (r *runs) begin() {
	r.mu.Lock()
	r.active++
	r.mu.Unlock()
}

// launch starts cmd (in a process group of its own) and keeps its group.
func (r *runs) launch(cmd *exec.Cmd) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := cmd.Start(); err != nil {
		return err
	}
	if r.groups == nil {
		r.groups = map[int]bool{}
	}
	r.groups[cmd.Process.Pid] = true
	return nil
}

// end ends a run whose tool had process group group (0: it never started)
// and sweeps: once no run is active, every process of the launcher's user
// goes; while others are (a speech engine stays up for minutes), every
// process outside their process groups goes, so what a run left behind
// never outlives it.
func (r *runs) end(group int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.active--
	delete(r.groups, group)
	if !r.sweep {
		return
	}
	if r.active > 0 {
		sweepOthers(r.groups)
		return
	}
	// Every process this user may signal but the launcher; then reap
	// what was reparented here (no run's child is left to wait for).
	_ = syscall.Kill(-1, syscall.SIGKILL)
	for {
		var ws syscall.WaitStatus
		if _, err := syscall.Wait4(-1, &ws, 0, nil); err != nil && !errors.Is(err, syscall.EINTR) {
			return // ECHILD: none left
		}
	}
}

// sweepOthers kills every live process of this user, the launcher aside,
// whose process group is none of keep. It scans /proc again until a scan
// kills nothing (a process may fork meanwhile), at most a few times. The
// killed are reaped by the next sweep with no run active (the launcher is
// their subreaper); reaping here could take an active run's child.
func sweepOthers(keep map[int]bool) {
	self, uid := os.Getpid(), strconv.Itoa(os.Getuid())
	for range 16 {
		entries, err := os.ReadDir("/proc")
		if err != nil {
			return
		}
		killed := false
		for _, e := range entries {
			pid, err := strconv.Atoi(e.Name())
			if err != nil || pid == self {
				continue
			}
			group, live, ok := procGroup(pid, uid)
			if !ok || !live || keep[group] {
				continue
			}
			if syscall.Kill(pid, syscall.SIGKILL) == nil {
				killed = true
			}
		}
		if !killed {
			return
		}
	}
}

// procGroup reads a process's group and whether it is still running (not
// a zombie); ok is false when it is gone or not of real uid uid.
func procGroup(pid int, uid string) (group int, live, ok bool) {
	dir := filepath.Join("/proc", strconv.Itoa(pid))
	status, err := os.ReadFile(filepath.Join(dir, "status"))
	if err != nil {
		return 0, false, false
	}
	mine := false
	for _, line := range strings.Split(string(status), "\n") {
		if f := strings.Fields(line); len(f) > 1 && f[0] == "Uid:" {
			mine = f[1] == uid
			break
		}
	}
	if !mine {
		return 0, false, false
	}
	stat, err := os.ReadFile(filepath.Join(dir, "stat"))
	if err != nil {
		return 0, false, false
	}
	// pid (comm) state ppid pgrp ...: comm may hold spaces and parentheses.
	i := strings.LastIndexByte(string(stat), ')')
	if i < 0 {
		return 0, false, false
	}
	f := strings.Fields(string(stat[i+1:]))
	if len(f) < 3 {
		return 0, false, false
	}
	group, err = strconv.Atoi(f[2])
	if err != nil {
		return 0, false, false
	}
	return group, f[0] != "Z" && f[0] != "X", true
}
