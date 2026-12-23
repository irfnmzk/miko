package sharing

import (
	"net"
	"strings"
)

type networkCard struct {
	Name      string
	Up        bool
	Loopback  bool
	Addresses []net.IP
}

var virtualCardPrefixes = []string{
	"docker", "br-", "veth", "virbr", "podman", "cni", "flannel", "kube",
	"tailscale", "utun", "tun", "tap", "wg", "zt", "vmnet", "vboxnet",
	"vethernet", "zerotier", "lxc", "lxd", "incus",
}

func ReadHomeAddress() string {
	return homeAddressOf(readNetworkCards())
}

func readNetworkCards() []networkCard {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	cards := make([]networkCard, 0, len(interfaces))
	for _, found := range interfaces {
		cards = append(cards, cardOf(found))
	}
	return cards
}

func cardOf(found net.Interface) networkCard {
	card := networkCard{
		Name:     found.Name,
		Up:       found.Flags&net.FlagUp != 0,
		Loopback: found.Flags&net.FlagLoopback != 0,
	}
	addresses, err := found.Addrs()
	if err != nil {
		return card
	}
	for _, address := range addresses {
		if network, isNetwork := address.(*net.IPNet); isNetwork {
			card.Addresses = append(card.Addresses, network.IP)
		}
	}
	return card
}

func homeAddressOf(cards []networkCard) string {
	for _, card := range cards {
		if !card.Up || card.Loopback || isVirtualCard(card.Name) {
			continue
		}
		for _, address := range card.Addresses {
			if isHomeAddress(address) {
				return address.String()
			}
		}
	}
	return ""
}

func isVirtualCard(name string) bool {
	lowered := strings.ToLower(name)
	for _, prefix := range virtualCardPrefixes {
		if strings.HasPrefix(lowered, prefix) {
			return true
		}
	}
	return false
}

func isHomeAddress(address net.IP) bool {
	version4 := address.To4()
	return version4 != nil && version4.IsPrivate()
}
