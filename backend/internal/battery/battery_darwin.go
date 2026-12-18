//go:build darwin

package battery

import (
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

var macOSBatteryPercentPattern = regexp.MustCompile(`([0-9]{1,3})%`)

func ReadPercent() (int, error) {
	output, err := exec.Command("pmset", "-g", "batt").Output()
	if err != nil {
		return 0, fmt.Errorf("read macOS battery status with pmset: %w", err)
	}
	return parseMacOSPercent(string(output))
}

func parseMacOSPercent(output string) (int, error) {
	match := macOSBatteryPercentPattern.FindStringSubmatch(output)
	if len(match) == 0 {
		if strings.Contains(output, "InternalBattery") {
			return 0, fmt.Errorf("could not parse macOS battery percentage")
		}
		return 0, ErrUnavailable
	}

	percent, err := strconv.Atoi(match[1])
	if err != nil || percent < 0 || percent > 100 {
		return 0, fmt.Errorf("macOS returned an invalid battery percentage")
	}
	return percent, nil
}
