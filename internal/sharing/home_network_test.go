package sharing

import (
	"net"
	"testing"
)

func card(name string, addresses ...string) networkCard {
	found := networkCard{Name: name, Up: true}
	for _, address := range addresses {
		found.Addresses = append(found.Addresses, net.ParseIP(address))
	}
	return found
}

func TestTheHomeAddressIsThePrivateAddressOfARealCard(t *testing.T) {
	cards := []networkCard{
		{Name: "lo", Up: true, Loopback: true, Addresses: []net.IP{net.ParseIP("127.0.0.1")}},
		card("docker0", "172.17.0.1"),
		card("tailscale0", "100.101.102.103"),
		card("vEthernet (WSL)", "172.30.16.1"),
		card("wlp2s0", "fe80::1", "192.168.1.20"),
	}
	if address := homeAddressOf(cards); address != "192.168.1.20" {
		t.Fatalf("address = %q", address)
	}
}

func TestAPublicAddressIsNeverTheHomeAddress(t *testing.T) {
	if address := homeAddressOf([]networkCard{card("eth0", "203.0.113.5")}); address != "" {
		t.Fatalf("address = %q", address)
	}
}

func TestACardThatIsDownIsSkipped(t *testing.T) {
	down := card("eth0", "10.0.0.5")
	down.Up = false
	if address := homeAddressOf([]networkCard{down, card("wlan0", "10.0.0.9")}); address != "10.0.0.9" {
		t.Fatalf("address = %q", address)
	}
}
