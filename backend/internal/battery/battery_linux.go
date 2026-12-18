//go:build linux

package battery

import (
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const linuxPowerSupplyPath = "/sys/class/power_supply"

func ReadPercent() (int, error) {
	return readLinuxPercent(linuxPowerSupplyPath)
}

func readLinuxPercent(powerSupplyPath string) (int, error) {
	supplies, err := os.ReadDir(powerSupplyPath)
	if errors.Is(err, os.ErrNotExist) {
		return 0, ErrUnavailable
	}
	if err != nil {
		return 0, fmt.Errorf("read Linux power supplies: %w", err)
	}

	var (
		totalPercent int
		batteryCount int
	)
	for _, supply := range supplies {
		supplyPath := filepath.Join(powerSupplyPath, supply.Name())
		typeData, err := os.ReadFile(filepath.Join(supplyPath, "type"))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return 0, fmt.Errorf("read Linux power supply type %q: %w", supply.Name(), err)
		}
		if !strings.EqualFold(strings.TrimSpace(string(typeData)), "Battery") {
			continue
		}

		percent, err := readLinuxBatteryPercent(supplyPath)
		if err != nil {
			return 0, fmt.Errorf("read Linux battery capacity %q: %w", supply.Name(), err)
		}

		totalPercent += percent
		batteryCount++
	}

	if batteryCount == 0 {
		return 0, ErrUnavailable
	}
	return totalPercent / batteryCount, nil
}

func readLinuxBatteryPercent(supplyPath string) (int, error) {
	capacityData, err := os.ReadFile(filepath.Join(supplyPath, "capacity"))
	if err == nil {
		percent, parseErr := strconv.Atoi(strings.TrimSpace(string(capacityData)))
		if parseErr != nil || percent < 0 || percent > 100 {
			return 0, fmt.Errorf("invalid capacity percentage")
		}
		return percent, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return 0, err
	}

	for _, attributes := range [][2]string{{"energy_now", "energy_full"}, {"charge_now", "charge_full"}} {
		currentData, currentErr := os.ReadFile(filepath.Join(supplyPath, attributes[0]))
		fullData, fullErr := os.ReadFile(filepath.Join(supplyPath, attributes[1]))
		if currentErr != nil && !errors.Is(currentErr, os.ErrNotExist) {
			return 0, currentErr
		}
		if fullErr != nil && !errors.Is(fullErr, os.ErrNotExist) {
			return 0, fullErr
		}
		if errors.Is(currentErr, os.ErrNotExist) || errors.Is(fullErr, os.ErrNotExist) {
			continue
		}

		current, currentErr := strconv.ParseInt(strings.TrimSpace(string(currentData)), 10, 64)
		full, fullErr := strconv.ParseInt(strings.TrimSpace(string(fullData)), 10, 64)
		if currentErr != nil || fullErr != nil || current < 0 || full <= 0 || current > full {
			return 0, fmt.Errorf("invalid current/full battery values")
		}
		return int(math.Round(float64(current) * 100 / float64(full))), nil
	}

	return 0, fmt.Errorf("battery exposes neither capacity nor energy/charge values")
}
