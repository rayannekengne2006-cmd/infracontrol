package battery

import (
	"fmt"
	"syscall"
	"unsafe"
)

var getSystemPowerStatus = syscall.NewLazyDLL("kernel32.dll").NewProc("GetSystemPowerStatus")

type systemPowerStatus struct {
	ACLineStatus        byte
	BatteryFlag         byte
	BatteryLifePercent  byte
	SystemStatusFlag    byte
	BatteryLifeTime     uint32
	BatteryFullLifeTime uint32
}

func ReadPercent() (int, error) {
	var status systemPowerStatus
	result, _, callErr := getSystemPowerStatus.Call(uintptr(unsafe.Pointer(&status)))
	if result == 0 {
		return 0, fmt.Errorf("GetSystemPowerStatus failed: %w", callErr)
	}

	if status.BatteryFlag&128 != 0 || status.BatteryLifePercent == 255 {
		return 0, ErrUnavailable
	}
	if status.BatteryLifePercent > 100 {
		return 0, fmt.Errorf("Windows returned an invalid battery percentage")
	}

	return int(status.BatteryLifePercent), nil
}
