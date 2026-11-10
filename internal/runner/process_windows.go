//go:build windows

package runner

import (
	"golang.org/x/sys/windows"
	"os/exec"
	"syscall"
	"unsafe"
)

func prepareProcess(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NEW_PROCESS_GROUP}
}
func protectProcess(cmd *exec.Cmd) (func() error, func()) {
	fallback := func() error { return killProcess(cmd) }
	job, e := windows.CreateJobObject(nil, nil)
	if e != nil {
		return fallback, func() {}
	}
	info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{}
	info.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	_, e = windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation, uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info)))
	if e != nil {
		windows.CloseHandle(job)
		return fallback, func() {}
	}
	p, e := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(cmd.Process.Pid))
	if e != nil {
		windows.CloseHandle(job)
		return fallback, func() {}
	}
	e = windows.AssignProcessToJobObject(job, p)
	windows.CloseHandle(p)
	if e != nil {
		windows.CloseHandle(job)
		return fallback, func() {}
	}
	return func() error {
		if err := windows.TerminateJobObject(job, 1); err != nil {
			return fallback()
		}
		return nil
	}, func() { windows.CloseHandle(job) }
}
func killProcess(cmd *exec.Cmd) error {
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		_ = cmd.Process.Kill()
		return err
	}
	defer windows.CloseHandle(snapshot)
	entry := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	children := map[uint32][]uint32{}
	for err = windows.Process32First(snapshot, &entry); err == nil; err = windows.Process32Next(snapshot, &entry) {
		children[entry.ParentProcessID] = append(children[entry.ParentProcessID], entry.ProcessID)
	}
	var terminate func(uint32)
	terminate = func(pid uint32) {
		for _, child := range children[pid] {
			terminate(child)
		}
		handle, e := windows.OpenProcess(windows.PROCESS_TERMINATE, false, pid)
		if e == nil {
			_ = windows.TerminateProcess(handle, 1)
			windows.CloseHandle(handle)
		}
	}
	terminate(uint32(cmd.Process.Pid))
	return nil
}
