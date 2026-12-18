//go:build darwin

package battery

import (
	"errors"
	"testing"
)

func TestParseMacOSPercent(t *testing.T) {
	percent, err := parseMacOSPercent("Now drawing from 'Battery Power'\n -InternalBattery-0 (id=123) 82%; discharging; 3:10 remaining")
	if err != nil {
		t.Fatalf("parseMacOSPercent() error = %v", err)
	}
	if percent != 82 {
		t.Fatalf("parseMacOSPercent() = %d, want 82", percent)
	}
}

func TestParseMacOSPercentUnavailable(t *testing.T) {
	_, err := parseMacOSPercent("Now drawing from 'AC Power'\n")
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("parseMacOSPercent() error = %v, want ErrUnavailable", err)
	}
}

func TestParseMacOSPercentRejectsInvalidValue(t *testing.T) {
	if _, err := parseMacOSPercent("-InternalBattery-0 120%; discharging"); err == nil {
		t.Fatal("parseMacOSPercent() accepted percentage above 100")
	}
}
