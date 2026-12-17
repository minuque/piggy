//go:build windows

package platform

import (
	"runtime"
	"slices"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var procGetProcessMemoryInfo = windows.NewLazySystemDLL("kernel32.dll").NewProc("K32GetProcessMemoryInfo")

type processMemoryCountersEx2 struct {
	cb                         uint32
	pageFaultCount             uint32
	peakWorkingSetSize         uintptr
	workingSetSize             uintptr
	quotaPeakPagedPoolUsage    uintptr
	quotaPagedPoolUsage        uintptr
	quotaPeakNonPagedPoolUsage uintptr
	quotaNonPagedPoolUsage     uintptr
	pagefileUsage              uintptr
	peakPagefileUsage          uintptr
	privateUsage               uintptr
	privateWorkingSetSize      uintptr
	sharedCommitUsage          uint64
}

func cpuPercentScale() float64 { return float64(runtime.NumCPU()) }

func filetimeDuration(ft windows.Filetime) time.Duration {
	return time.Duration((uint64(ft.HighDateTime)<<32 | uint64(ft.LowDateTime)) * 100)
}

func readProcessSamples(pids []int) map[int]procSample {
	out := make(map[int]procSample, len(pids))
	for _, pid := range pids {
		h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
		if err != nil {
			continue
		}
		var created, exited, kernel, user windows.Filetime
		if windows.GetProcessTimes(h, &created, &exited, &kernel, &user) != nil {
			_ = windows.CloseHandle(h)
			continue
		}
		sm := procSample{cpu: filetimeDuration(kernel) + filetimeDuration(user)}
		var mc processMemoryCountersEx2
		mc.cb = uint32(unsafe.Sizeof(mc))
		if r, _, _ := procGetProcessMemoryInfo.Call(uintptr(h), uintptr(unsafe.Pointer(&mc)), uintptr(mc.cb)); r != 0 {
			sm.memory = uint64(mc.privateWorkingSetSize)
		} else {
			mc.cb = uint32(unsafe.Offsetof(mc.privateUsage))
			if r, _, _ := procGetProcessMemoryInfo.Call(uintptr(h), uintptr(unsafe.Pointer(&mc)), uintptr(mc.cb)); r != 0 {
				sm.memory = uint64(mc.workingSetSize)
			}
		}
		_ = windows.CloseHandle(h)
		out[pid] = sm
	}
	return out
}

func AppProcessIDs(self, gateway int) []int {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return compactPIDs(self, gateway)
	}
	defer windows.CloseHandle(snap)
	children := map[int][]int{}
	var e windows.ProcessEntry32
	e.Size = uint32(unsafe.Sizeof(e))
	for err = windows.Process32First(snap, &e); err == nil; err = windows.Process32Next(snap, &e) {
		children[int(e.ParentProcessID)] = append(children[int(e.ParentProcessID)], int(e.ProcessID))
	}
	out := []int{self}
	for i := 0; i < len(out); i++ {
		if out[i] == gateway {
			continue
		}
		out = append(out, children[out[i]]...)
	}
	if gateway > 0 && !slices.Contains(out, gateway) {
		out = append(out, gateway)
	}
	return out
}
