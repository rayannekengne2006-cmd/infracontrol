//go:build !windows && !darwin && !linux

package battery

import "fmt"

func ReadPercent() (int, error) {
	return 0, fmt.Errorf("battery collection is not supported on this operating system")
}
