//go:build linux

package battery

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestReadLinuxPercent(t *testing.T) {
	powerSupplyPath := t.TempDir()
	writePowerSupplyFile(t, powerSupplyPath, "BAT0", "type", "Battery\n")
	writePowerSupplyFile(t, powerSupplyPath, "BAT0", "capacity", "73\n")
	writePowerSupplyFile(t, powerSupplyPath, "AC", "type", "Mains\n")
	writePowerSupplyFile(t, powerSupplyPath, "AC", "capacity", "100\n")

	percent, err := readLinuxPercent(powerSupplyPath)
	if err != nil {
		t.Fatalf("readLinuxPercent() error = %v", err)
	}
	if percent != 73 {
		t.Fatalf("readLinuxPercent() = %d, want 73", percent)
	}
}

func TestReadLinuxPercentAveragesBatteries(t *testing.T) {
	powerSupplyPath := t.TempDir()
	writePowerSupplyFile(t, powerSupplyPath, "BAT0", "type", "Battery\n")
	writePowerSupplyFile(t, powerSupplyPath, "BAT0", "capacity", "60\n")
	writePowerSupplyFile(t, powerSupplyPath, "BAT1", "type", "Battery\n")
	writePowerSupplyFile(t, powerSupplyPath, "BAT1", "capacity", "80\n")

	percent, err := readLinuxPercent(powerSupplyPath)
	if err != nil {
		t.Fatalf("readLinuxPercent() error = %v", err)
	}
	if percent != 70 {
		t.Fatalf("readLinuxPercent() = %d, want 70", percent)
	}
}

func TestReadLinuxPercentUsesEnergyWhenCapacityIsUnavailable(t *testing.T) {
	powerSupplyPath := t.TempDir()
	writePowerSupplyFile(t, powerSupplyPath, "BAT0", "type", "Battery\n")
	writePowerSupplyFile(t, powerSupplyPath, "BAT0", "energy_now", "750\n")
	writePowerSupplyFile(t, powerSupplyPath, "BAT0", "energy_full", "1000\n")

	percent, err := readLinuxPercent(powerSupplyPath)
	if err != nil {
		t.Fatalf("readLinuxPercent() error = %v", err)
	}
	if percent != 75 {
		t.Fatalf("readLinuxPercent() = %d, want 75", percent)
	}
}

func TestReadLinuxPercentUnavailableWithoutBattery(t *testing.T) {
	powerSupplyPath := t.TempDir()
	writePowerSupplyFile(t, powerSupplyPath, "AC", "type", "Mains\n")

	_, err := readLinuxPercent(powerSupplyPath)
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("readLinuxPercent() error = %v, want ErrUnavailable", err)
	}
}

func TestReadLinuxPercentRejectsInvalidCapacity(t *testing.T) {
	powerSupplyPath := t.TempDir()
	writePowerSupplyFile(t, powerSupplyPath, "BAT0", "type", "Battery\n")
	writePowerSupplyFile(t, powerSupplyPath, "BAT0", "capacity", "101\n")

	if _, err := readLinuxPercent(powerSupplyPath); err == nil {
		t.Fatal("readLinuxPercent() accepted capacity above 100")
	}
}

func writePowerSupplyFile(t *testing.T, root, supply, name, content string) {
	t.Helper()
	directory := filepath.Join(root, supply)
	if err := os.MkdirAll(directory, 0700); err != nil {
		t.Fatalf("create power supply directory: %v", err)
	}
	if err := os.WriteFile(filepath.Join(directory, name), []byte(content), 0600); err != nil {
		t.Fatalf("write power supply file: %v", err)
	}
}
