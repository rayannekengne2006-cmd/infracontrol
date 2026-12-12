//go:build !windows

package battery

import "fmt"

func ReadPercent() (int, error) {
	return 0, fmt.Errorf("battery collection is only supported on Windows in this version")
}
