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
	if r.active > 0 && sweepOthers(r.groups) {
		for g := range r.groups {
			_ = syscall.Kill(-g, syscall.SIGCONT)
		}
		return
	}
	// No run is active, or a sweep beside the active ones did not settle:
	// every process this user may signal but the launcher goes (the active
	// runs fail); then reap what was reparented here.
	_ = syscall.Kill(-1, syscall.SIGKILL)
	for {
		var ws syscall.WaitStatus
		if _, err := syscall.Wait4(-1, &ws, 0, nil); err != nil && !errors.Is(err, syscall.EINTR) {
			return // ECHILD: none left
		}
	}
}

// sweepOthers kills every live process of this user, the launcher aside,
// whose process group is none of keep, and reaps those the launcher is the
// parent of (it is their subreaper), so that a busy launcher never keeps
// zombies against its user's process limit. Each scan of /proc first stops
// every process of this user (kill -1 SIGSTOP, sent to all at once), so
// that none hops to a new pid during the scan; something may still wake
// one (a SIGCONT it arranged), so it scans again until a scan finds no new
// process to kill, at most a few times, and reports whether it got there.
// The caller resumes keep's groups. A tool's pid is its group: keep's are
// never reaped here (their run waits for them).
func sweepOthers(keep map[int]bool) bool {
	self, uid := os.Getpid(), strconv.Itoa(os.Getuid())
	killed := map[int]bool{}
	for range 16 {
		_ = syscall.Kill(-1, syscall.SIGSTOP)
		entries, err := os.ReadDir("/proc")
		if err != nil {
			return false
		}
		found := false
		for _, e := range entries {
			pid, err := strconv.Atoi(e.Name())
			if err != nil || pid == self || keep[pid] {
				continue
			}
			p, ok := procInfo(pid, uid)
			if !ok || keep[p.group] {
				continue
			}
			if p.live && syscall.Kill(pid, syscall.SIGKILL) == nil && !killed[pid] {
				killed[pid] = true
				found = true
			}
			if p.parent == self {
				// Killed now or before: reap it once it is gone (a later
				// sweep takes one that is not yet).
				var ws syscall.WaitStatus
				_, _ = syscall.Wait4(pid, &ws, syscall.WNOHANG, nil)
			}
		}
		if !found {
			return true
		}
	}
	return false
}

// proc is what sweepOthers reads of a process.
type proc struct {
	group, parent int
	live          bool // not a zombie
}

// procInfo reads a process's group, parent and state; ok is false when it
// is gone or not of real uid uid.
func procInfo(pid int, uid string) (proc, bool) {
	dir := filepath.Join("/proc", strconv.Itoa(pid))
	status, err := os.ReadFile(filepath.Join(dir, "status"))
	if err != nil {
		return proc{}, false
	}
	mine := false
	for _, line := range strings.Split(string(status), "\n") {
		if f := strings.Fields(line); len(f) > 1 && f[0] == "Uid:" {
			mine = f[1] == uid
			break
		}
	}
	if !mine {
		return proc{}, false
	}
	stat, err := os.ReadFile(filepath.Join(dir, "stat"))
	if err != nil {
		return proc{}, false
	}
	// pid (comm) state ppid pgrp ...: comm may hold spaces and parentheses.
	i := strings.LastIndexByte(string(stat), ')')
	if i < 0 {
		return proc{}, false
	}
	f := strings.Fields(string(stat[i+1:]))
	if len(f) < 3 {
		return proc{}, false
	}
	parent, err1 := strconv.Atoi(f[1])
	group, err2 := strconv.Atoi(f[2])
	if err1 != nil || err2 != nil {
		return proc{}, false
	}
	return proc{group: group, parent: parent, live: f[0] != "Z" && f[0] != "X"}, true
}
