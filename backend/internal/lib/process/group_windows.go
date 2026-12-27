package process

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

type processGroup struct {
	mu           sync.Mutex
	job          windows.Handle
	isAssigned   bool
	stopErr      error
	isStopping   bool
	members      []windows.Handle
	terminateJob func(windows.Handle, uint32) error
	assign       func(windows.Handle, windows.Handle) error
	resume       func(windows.Handle) (uint32, error)
}

type gatedInput struct {
	source  io.Reader
	ready   chan struct{}
	canRead bool
}

func (i *gatedInput) Read(buffer []byte) (int, error) {
	<-i.ready
	if !i.canRead {
		return 0, io.EOF
	}
	return i.source.Read(buffer)
}

func (g *processGroup) launch(ctx context.Context, cmd *exec.Cmd, _ Spec) error {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return fmt.Errorf("create job: %w", err)
	}
	g.job = job
	if err := setJobLimits(job, 0); err != nil {
		_ = windows.CloseHandle(job)
		return fmt.Errorf("configure job: %w", err)
	}
	if g.terminateJob == nil {
		g.terminateJob = windows.TerminateJobObject
	}
	if g.assign == nil {
		g.assign = windows.AssignProcessToJobObject
	}
	if g.resume == nil {
		g.resume = windows.ResumeThread
	}
	input := &gatedInput{source: cmd.Stdin, ready: make(chan struct{})}
	if _, isFile := cmd.Stdin.(*os.File); cmd.Stdin != nil && !isFile {
		cmd.Stdin = input
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: windows.CREATE_SUSPENDED | windows.CREATE_NEW_PROCESS_GROUP | windows.CREATE_NO_WINDOW,
	}
	cmd.Cancel = func() error {
		g.mu.Lock()
		defer g.mu.Unlock()
		if !g.isAssigned {
			return cmd.Process.Kill()
		}
		return g.terminate()
	}
	if err := cmd.Start(); err != nil {
		_ = windows.CloseHandle(job)
		return err
	}
	var launchErr error
	err = cmd.Process.WithHandle(func(handle uintptr) {
		launchErr = g.activate(ctx, windows.Handle(handle), input)
	})
	close(input.ready)
	if err != nil || launchErr != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return errors.Join(err, launchErr, g.finish())
	}
	return nil
}

func (g *processGroup) activate(ctx context.Context, process windows.Handle, input *gatedInput) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := g.assign(g.job, process); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		state, waitErr := windows.WaitForSingleObject(process, 0)
		if waitErr == nil && state == windows.WAIT_OBJECT_0 {
			return nil
		}
		return fmt.Errorf("assign process to job: %w", err)
	}
	g.mu.Lock()
	g.isAssigned = true
	g.mu.Unlock()
	thread, err := openPrimaryThread(process)
	if err != nil {
		return fmt.Errorf("open primary thread: %w", err)
	}
	defer func() { _ = windows.CloseHandle(thread) }()
	if err := ctx.Err(); err != nil {
		return err
	}
	count, err := g.resume(thread)
	if err != nil {
		return fmt.Errorf("resume primary thread: %w", err)
	}
	if count != 1 {
		return fmt.Errorf("unexpected suspend count %d", count)
	}
	input.canRead = true
	return nil
}

// Go closes the initial thread handle.
func openPrimaryThread(process windows.Handle) (windows.Handle, error) {
	pid, err := windows.GetProcessId(process)
	if err != nil {
		return 0, err
	}
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPTHREAD, 0)
	if err != nil {
		return 0, err
	}
	defer func() { _ = windows.CloseHandle(snapshot) }()
	var entry windows.ThreadEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	var id uint32
	for err = windows.Thread32First(snapshot, &entry); err == nil; err = windows.Thread32Next(snapshot, &entry) {
		if entry.OwnerProcessID == pid {
			if id != 0 {
				return 0, windows.ERROR_INVALID_DATA
			}
			id = entry.ThreadID
		}
	}
	if !errors.Is(err, windows.ERROR_NO_MORE_FILES) {
		return 0, err
	}
	if id == 0 {
		return 0, windows.ERROR_NOT_FOUND
	}
	thread, err := windows.OpenThread(windows.THREAD_QUERY_LIMITED_INFORMATION|windows.THREAD_SUSPEND_RESUME, false, id)
	if err != nil {
		return 0, err
	}
	owner, _, _ := windows.NewLazySystemDLL("kernel32.dll").NewProc("GetProcessIdOfThread").Call(uintptr(thread))
	state, err := windows.WaitForSingleObject(process, 0)
	if owner != uintptr(pid) || err != nil || state != uint32(windows.WAIT_TIMEOUT) {
		_ = windows.CloseHandle(thread)
		return 0, windows.ERROR_INVALID_HANDLE
	}
	return thread, nil
}

func (g *processGroup) observe(cmd *exec.Cmd) error {
	var waitErr error
	err := cmd.Process.WithHandle(func(handle uintptr) {
		_, waitErr = windows.WaitForSingleObject(windows.Handle(handle), windows.INFINITE)
	})
	return errors.Join(err, waitErr)
}

func setJobLimits(job windows.Handle, flags uint32) error {
	var limits windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	limits.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE | flags
	_, err := windows.SetInformationJobObject(
		job,
		windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&limits)),
		uint32(unsafe.Sizeof(limits)),
	)
	return err
}

func (g *processGroup) terminate() error {
	if g.isStopping {
		return g.stopErr
	}
	g.isStopping = true

	// A zero active-process limit prevents a worker from adding children after the snapshot.
	limitErr := setJobLimits(g.job, windows.JOB_OBJECT_LIMIT_ACTIVE_PROCESS)
	members, openErr := openJobMembers(g.job)
	g.members = members
	g.stopErr = errors.Join(limitErr, openErr)

	if err := g.terminateJob(g.job, 1); err != nil {
		// Kill on last close must release inherited pipes before Wait can join the readers.
		g.stopErr = errors.Join(g.stopErr, err, g.closeJob())
	}
	return g.stopErr
}

func (g *processGroup) closeJob() error {
	err := windows.CloseHandle(g.job)
	g.job = 0
	return err
}

func (g *processGroup) force() {
	g.mu.Lock()
	defer g.mu.Unlock()
	_ = g.terminate()
}

func (g *processGroup) finish() error {
	g.mu.Lock()
	defer g.mu.Unlock()
	_ = g.terminate()
	var err error
	if g.job != 0 {
		err = waitForEmptyJob(g.job)
		err = errors.Join(err, g.closeJob())
	}

	for _, member := range g.members {
		_, waitErr := windows.WaitForSingleObject(member, windows.INFINITE)
		err = errors.Join(err, waitErr, windows.CloseHandle(member))
	}
	g.members = nil
	return errors.Join(g.stopErr, err)
}

func waitForEmptyJob(job windows.Handle) error {
	// JOBOBJECT_BASIC_ACCOUNTING_INFORMATION is absent from x/sys/windows.
	var accounting struct {
		times                                 [4]int64
		pageFaults, total, active, terminated uint32
	}
	for {
		err := windows.QueryInformationJobObject(
			job,
			windows.JobObjectBasicAccountingInformation,
			uintptr(unsafe.Pointer(&accounting)),
			uint32(unsafe.Sizeof(accounting)),
			nil,
		)
		if err != nil || accounting.active == 0 {
			return err
		}
		<-time.After(time.Millisecond)
	}
}

func (r *Running) WaitForGroup(_ func(error)) error { return r.Wait() }

// Job accounting can reach zero before the process handles become signalled.
func openJobMembers(job windows.Handle) ([]windows.Handle, error) {
	for capacity := 16; ; capacity *= 2 {
		// JOBOBJECT_BASIC_PROCESS_ID_LIST starts with two DWORDs followed by pointer-sized IDs.
		const headerWords = 8 / unsafe.Sizeof(uintptr(0))
		buffer := make([]uintptr, capacity+int(headerWords))
		err := windows.QueryInformationJobObject(
			job,
			windows.JobObjectBasicProcessIdList,
			uintptr(unsafe.Pointer(&buffer[0])),
			uint32(len(buffer))*uint32(unsafe.Sizeof(buffer[0])),
			nil,
		)
		if errors.Is(err, windows.ERROR_MORE_DATA) {
			continue
		}
		if err != nil {
			return nil, err
		}
		count := (*[2]uint32)(unsafe.Pointer(&buffer[0]))[1]
		var members []windows.Handle
		for _, pid := range buffer[headerWords : headerWords+uintptr(count)] {
			process, err := windows.OpenProcess(
				windows.SYNCHRONIZE|windows.PROCESS_QUERY_LIMITED_INFORMATION,
				false,
				uint32(pid),
			)
			if errors.Is(err, windows.ERROR_INVALID_PARAMETER) {
				continue
			}
			if err != nil {
				return members, err
			}
			var member int32
			ok, _, checkErr := windows.NewLazySystemDLL("kernel32.dll").
				NewProc("IsProcessInJob").
				Call(uintptr(process), uintptr(job), uintptr(unsafe.Pointer(&member)))
			if ok == 0 || member == 0 {
				_ = windows.CloseHandle(process)
				if ok == 0 {
					return members, checkErr
				}
				continue
			}
			members = append(members, process)
		}
		return members, nil
	}
}
