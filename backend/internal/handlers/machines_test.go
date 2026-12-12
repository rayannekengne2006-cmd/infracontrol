package handlers

import "testing"

func TestValidateMachineRequest(t *testing.T) {
	ipv4 := "192.168.1.10"
	ipv6 := "2001:db8::1"
	mac := "00:11:22:33:44:55"

	request := MachineRequest{
		Hostname: "srv-prod",
		IPv4:     &ipv4,
		IPv6:     &ipv6,
		MAC:      &mac,
	}

	if message := validateMachineRequest(request); message != "" {
		t.Fatalf("expected valid request, got %q", message)
	}
}

func TestValidateMachineRequestRejectsInvalidIP(t *testing.T) {
	ipv4 := "not-an-ip"
	request := MachineRequest{
		Hostname: "srv-prod",
		IPv4:     &ipv4,
	}

	if message := validateMachineRequest(request); message == "" {
		t.Fatal("expected invalid IPv4 to be rejected")
	}
}
