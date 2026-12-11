// Copyright IBM Corp. 2019, 2026
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/hashicorp/nomad-driver-podman/api"
)

// execSessionGrace is how long the processes of an exec session have to exit
// after SIGHUP before the driver sends SIGKILL.
const execSessionGrace = 2 * time.Second

// endExecSession ends an exec session whose attach ended before its command
// exited, because podman keeps the command running until it is told
// otherwise. Podman's forced remove signals only the exec's own process, and
// a shell puts each background job in a process group of its own, so the
// driver first signals every process in the command's session.
func (d *Driver) endExecSession(client *api.API, sessionId string) {
	inspectData, err := client.ExecInspect(d.ctx, sessionId)
	if err != nil {
		d.logger.Warn("Unable to inspect exec session", "sessionId", sessionId, "error", err)
	} else if inspectData.Running {
		signalExecSession(inspectData.Pid)
	}

	if err := client.ExecRemove(d.ctx, sessionId, true); err != nil {
		d.logger.Warn("Unable to remove exec session", "sessionId", sessionId, "error", err)
	}
}

// signalExecSession sends SIGHUP, as a terminal hangup does, to every process
// in the session that pid leads, then SIGKILL to whatever is left after
// execSessionGrace. It does nothing unless pid leads its own session, which a
// TTY exec does, so it never signals a session the exec only joined.
func signalExecSession(pid int) {
	if pid <= 0 || processSession(pid) != pid {
		return
	}

	signalSession(pid, syscall.SIGHUP)
	deadline := time.Now().Add(execSessionGrace)
	for len(sessionMembers(pid)) > 0 && time.Now().Before(deadline) {
		time.Sleep(100 * time.Millisecond)
	}
	signalSession(pid, syscall.SIGKILL)
}

func signalSession(session int, signal syscall.Signal) {
	for _, pid := range sessionMembers(session) {
		_ = syscall.Kill(pid, signal)
	}
}

// sessionMembers returns the processes in session that have not exited. An
// exited process stays in /proc until it is reaped, which a container's init
// may never do.
func sessionMembers(session int) []int {
	paths, _ := filepath.Glob("/proc/[0-9]*/stat")
	var pids []int
	for _, path := range paths {
		stat, ok := readProcStat(path)
		if ok && stat.session == session && stat.state != "Z" {
			pids = append(pids, stat.pid)
		}
	}
	return pids
}

func processSession(pid int) int {
	stat, ok := readProcStat(filepath.Join("/proc", strconv.Itoa(pid), "stat"))
	if !ok {
		return 0
	}
	return stat.session
}

type procStat struct {
	pid     int
	state   string
	session int
}

// readProcStat reads a process's pid, state and session from its stat file.
// The command name may hold spaces and parentheses, so the fields after it
// are split from its last ")".
func readProcStat(path string) (procStat, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return procStat{}, false
	}

	text := string(data)
	space := strings.IndexByte(text, ' ')
	nameEnd := strings.LastIndexByte(text, ')')
	if space < 0 || nameEnd < space {
		return procStat{}, false
	}

	// state, ppid, pgrp, session
	fields := strings.Fields(text[nameEnd+1:])
	if len(fields) < 4 {
		return procStat{}, false
	}

	pid, err := strconv.Atoi(text[:space])
	if err != nil {
		return procStat{}, false
	}
	session, err := strconv.Atoi(fields[3])
	if err != nil {
		return procStat{}, false
	}
	return procStat{pid: pid, state: fields[0], session: session}, true
}
