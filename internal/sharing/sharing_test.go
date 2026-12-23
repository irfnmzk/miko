package sharing

import (
	"context"
	"net"
	"net/http"
	"os"
	"path/filepath"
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

type fakeHome struct {
	mutex   sync.Mutex
	address string
}

func (fake *fakeHome) read() string {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	return fake.address
}

func (fake *fakeHome) set(address string) {
	fake.mutex.Lock()
	fake.address = address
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

const homeAddress = "192.168.1.20"

var (
	overTailscale = api.SharingRequest{On: true, Network: api.SharingTailscale}
	overHome      = api.SharingRequest{On: true, Network: api.SharingHomeNetwork}
	turnOff       = api.SharingRequest{On: false}
)

type testService struct {
	*Service
	tailnet  *fakeTailnet
	home     *fakeHome
	recorded *listens
}

func openService(t *testing.T, folder string, node tailnet.Node) testService {
	t.Helper()
	fake := &fakeTailnet{node: node}
	home := &fakeHome{address: homeAddress}
	recorded := &listens{}
	service := Open(Options{Home: folder, Port: "7420", Read: fake.read, ReadHome: home.read, Listen: recorded.listen})
	service.Serve(http.NotFoundHandler())
	t.Cleanup(service.Close)
	return testService{Service: service, tailnet: fake, home: home, recorded: recorded}
}

func TestSharingIsOffUntilTurnedOn(t *testing.T) {
	service := openService(t, t.TempDir(), readyNode)
	status := service.Status(context.Background())
	if status.On || status.Address != "" || len(service.recorded.addresses) != 0 {
		t.Fatalf("status = %+v, listens = %v", status, service.recorded.addresses)
	}
	if status.Tailscale != api.TailscaleReady {
		t.Fatalf("tailscale = %s", status.Tailscale)
	}
}

func TestTurningSharingOnListensOnlyOnTheTailnetAddress(t *testing.T) {
	service := openService(t, t.TempDir(), readyNode)
	status, err := service.Set(context.Background(), overTailscale)
	if err != nil {
		t.Fatalf("set: %v", err)
	}
	if status.Address != "http://desk.tail.ts.net:7420" {
		t.Fatalf("address = %q", status.Address)
	}
	if !slices.Equal(service.recorded.addresses, []string{"100.1.2.3:7420"}) {
		t.Fatalf("listens = %v", service.recorded.addresses)
	}
	if !slices.Contains(service.Hosts(), "desk.tail.ts.net") {
		t.Fatalf("hosts = %v", service.Hosts())
	}
}

func TestSharingWaitsWhileTailscaleIsStopped(t *testing.T) {
	service := openService(t, t.TempDir(), tailnet.Node{State: tailnet.Stopped})
	status, _ := service.Set(context.Background(), overTailscale)
	if status.Address != "" || len(service.recorded.addresses) != 0 || service.Hosts() != nil {
		t.Fatalf("status = %+v, listens = %v", status, service.recorded.addresses)
	}
	service.tailnet.set(readyNode)
	if service.Status(context.Background()).Address == "" {
		t.Fatal("sharing didn't start once Tailscale was up")
	}
}

func TestANewTailnetAddressIsListenedOnAgain(t *testing.T) {
	service := openService(t, t.TempDir(), readyNode)
	service.Set(context.Background(), overTailscale)
	service.tailnet.set(tailnet.Node{State: tailnet.Ready, IPv4: "100.9.9.9", Name: "desk.tail.ts.net"})
	service.Status(context.Background())
	if !slices.Equal(service.recorded.addresses, []string{"100.1.2.3:7420", "100.9.9.9:7420"}) {
		t.Fatalf("listens = %v", service.recorded.addresses)
	}
}

func TestTurningSharingOffStopsListening(t *testing.T) {
	service := openService(t, t.TempDir(), readyNode)
	service.Set(context.Background(), overTailscale)
	status, _ := service.Set(context.Background(), turnOff)
	if status.On || status.Address != "" || service.Hosts() != nil {
		t.Fatalf("status = %+v, hosts = %v", status, service.Hosts())
	}
}

func TestSharingStaysOnAfterARestart(t *testing.T) {
	home := t.TempDir()
	first := openService(t, home, readyNode)
	first.Set(context.Background(), overTailscale)
	first.Close()
	second := openService(t, home, readyNode)
	if second.Status(context.Background()).Address == "" {
		t.Fatal("sharing was off after a restart")
	}
}

func TestAClosedServiceNeverListensAgain(t *testing.T) {
	service := openService(t, t.TempDir(), readyNode)
	service.Set(context.Background(), overTailscale)
	service.Close()
	service.Status(context.Background())
	if len(service.recorded.addresses) != 1 || service.Hosts() != nil {
		t.Fatalf("listens = %v, hosts = %v", service.recorded.addresses, service.Hosts())
	}
}

func TestANewWorkspaceSharesOverTheHomeNetwork(t *testing.T) {
	service := openService(t, t.TempDir(), tailnet.Node{State: tailnet.Missing})
	status := service.Status(context.Background())
	if status.Network != api.SharingHomeNetwork || status.HomeAddress != homeAddress {
		t.Fatalf("status = %+v", status)
	}
}

func TestSharingOverTheHomeNetworkListensOnlyOnItsAddress(t *testing.T) {
	service := openService(t, t.TempDir(), tailnet.Node{State: tailnet.Missing})
	status, err := service.Set(context.Background(), overHome)
	if err != nil {
		t.Fatalf("set: %v", err)
	}
	if status.Address != "http://192.168.1.20:7420" {
		t.Fatalf("address = %q", status.Address)
	}
	if !slices.Equal(service.recorded.addresses, []string{"192.168.1.20:7420"}) {
		t.Fatalf("listens = %v", service.recorded.addresses)
	}
	if !slices.Equal(service.Hosts(), []string{homeAddress}) {
		t.Fatalf("hosts = %v", service.Hosts())
	}
}

func TestSharingWaitsWhileThePCIsOffTheHomeNetwork(t *testing.T) {
	service := openService(t, t.TempDir(), readyNode)
	service.home.set("")
	status, _ := service.Set(context.Background(), overHome)
	if status.Address != "" || len(service.recorded.addresses) != 0 {
		t.Fatalf("status = %+v, listens = %v", status, service.recorded.addresses)
	}
	service.home.set(homeAddress)
	if service.Status(context.Background()).Address == "" {
		t.Fatal("sharing didn't start once the PC joined a network")
	}
}

func TestSwitchingNetworksMovesTheListener(t *testing.T) {
	service := openService(t, t.TempDir(), readyNode)
	service.Set(context.Background(), overHome)
	status, _ := service.Set(context.Background(), overTailscale)
	if status.Address != "http://desk.tail.ts.net:7420" {
		t.Fatalf("address = %q", status.Address)
	}
	if !slices.Equal(service.recorded.addresses, []string{"192.168.1.20:7420", "100.1.2.3:7420"}) {
		t.Fatalf("listens = %v", service.recorded.addresses)
	}
	if slices.Contains(service.Hosts(), homeAddress) {
		t.Fatalf("hosts = %v", service.Hosts())
	}
}

func TestTurningOffKeepsTheChosenNetwork(t *testing.T) {
	service := openService(t, t.TempDir(), readyNode)
	service.Set(context.Background(), overTailscale)
	status, _ := service.Set(context.Background(), turnOff)
	if status.Network != api.SharingTailscale {
		t.Fatalf("network = %s", status.Network)
	}
}

func TestSharingSavedBeforeTheChoiceStaysOnTailscale(t *testing.T) {
	folder := t.TempDir()
	if err := os.WriteFile(filepath.Join(folder, settingsFile), []byte(`{"on":true}`), 0o600); err != nil {
		t.Fatal(err)
	}
	service := openService(t, folder, readyNode)
	status := service.Status(context.Background())
	if status.Network != api.SharingTailscale || status.Address != "http://desk.tail.ts.net:7420" {
		t.Fatalf("status = %+v", status)
	}
}
