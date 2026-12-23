package sharing

import (
	"context"
	"net"
	"net/http"
	"slices"
	"sync"
	"testing"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/tailnet"
)

type fakeTailnet struct {
	mutex sync.Mutex
	node  tailnet.Node
}

func (fake *fakeTailnet) read(context.Context) tailnet.Node {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	return fake.node
}

func (fake *fakeTailnet) set(node tailnet.Node) {
	fake.mutex.Lock()
	fake.node = node
	fake.mutex.Unlock()
}

type listens struct {
	mutex     sync.Mutex
	addresses []string
}

func (recorded *listens) listen(address string) (net.Listener, error) {
	recorded.mutex.Lock()
	recorded.addresses = append(recorded.addresses, address)
	recorded.mutex.Unlock()
	return net.Listen("tcp", "127.0.0.1:0")
}

var readyNode = tailnet.Node{State: tailnet.Ready, IPv4: "100.1.2.3", Name: "desk.tail.ts.net"}

func openService(t *testing.T, home string, node tailnet.Node) (*Service, *fakeTailnet, *listens) {
	t.Helper()
	fake := &fakeTailnet{node: node}
	recorded := &listens{}
	service := Open(Options{Home: home, Port: "7420", Read: fake.read, Listen: recorded.listen})
	service.Serve(http.NotFoundHandler())
	t.Cleanup(service.Close)
	return service, fake, recorded
}

func TestSharingIsOffUntilTurnedOn(t *testing.T) {
	service, _, recorded := openService(t, t.TempDir(), readyNode)
	status := service.Status(context.Background())
	if status.On || status.Address != "" || len(recorded.addresses) != 0 {
		t.Fatalf("status = %+v, listens = %v", status, recorded.addresses)
	}
	if status.Tailscale != api.TailscaleReady {
		t.Fatalf("tailscale = %s", status.Tailscale)
	}
}

func TestTurningSharingOnListensOnlyOnTheTailnetAddress(t *testing.T) {
	service, _, recorded := openService(t, t.TempDir(), readyNode)
	status, err := service.Set(context.Background(), true)
	if err != nil {
		t.Fatalf("set: %v", err)
	}
	if status.Address != "http://desk.tail.ts.net:7420" {
		t.Fatalf("address = %q", status.Address)
	}
	if !slices.Equal(recorded.addresses, []string{"100.1.2.3:7420"}) {
		t.Fatalf("listens = %v", recorded.addresses)
	}
	if !slices.Contains(service.Hosts(), "desk.tail.ts.net") {
		t.Fatalf("hosts = %v", service.Hosts())
	}
}

func TestSharingWaitsWhileTailscaleIsStopped(t *testing.T) {
	service, fake, recorded := openService(t, t.TempDir(), tailnet.Node{State: tailnet.Stopped})
	status, _ := service.Set(context.Background(), true)
	if status.Address != "" || len(recorded.addresses) != 0 || service.Hosts() != nil {
		t.Fatalf("status = %+v, listens = %v", status, recorded.addresses)
	}
	fake.set(readyNode)
	if service.Status(context.Background()).Address == "" {
		t.Fatal("sharing didn't start once Tailscale was up")
	}
}

func TestANewTailnetAddressIsListenedOnAgain(t *testing.T) {
	service, fake, recorded := openService(t, t.TempDir(), readyNode)
	service.Set(context.Background(), true)
	fake.set(tailnet.Node{State: tailnet.Ready, IPv4: "100.9.9.9", Name: "desk.tail.ts.net"})
	service.Status(context.Background())
	if !slices.Equal(recorded.addresses, []string{"100.1.2.3:7420", "100.9.9.9:7420"}) {
		t.Fatalf("listens = %v", recorded.addresses)
	}
}

func TestTurningSharingOffStopsListening(t *testing.T) {
	service, _, _ := openService(t, t.TempDir(), readyNode)
	service.Set(context.Background(), true)
	status, _ := service.Set(context.Background(), false)
	if status.On || status.Address != "" || service.Hosts() != nil {
		t.Fatalf("status = %+v, hosts = %v", status, service.Hosts())
	}
}

func TestSharingStaysOnAfterARestart(t *testing.T) {
	home := t.TempDir()
	first, _, _ := openService(t, home, readyNode)
	first.Set(context.Background(), true)
	first.Close()
	second, _, _ := openService(t, home, readyNode)
	if second.Status(context.Background()).Address == "" {
		t.Fatal("sharing was off after a restart")
	}
}

func TestAClosedServiceNeverListensAgain(t *testing.T) {
	service, _, recorded := openService(t, t.TempDir(), readyNode)
	service.Set(context.Background(), true)
	service.Close()
	service.Status(context.Background())
	if len(recorded.addresses) != 1 || service.Hosts() != nil {
		t.Fatalf("listens = %v, hosts = %v", recorded.addresses, service.Hosts())
	}
}
