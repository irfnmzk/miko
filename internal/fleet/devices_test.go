package fleet

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"golang.org/x/crypto/ssh"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/device"
)

func deviceEndpoint(service *Service) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		token, _ := strings.CutPrefix(request.Header.Get("Authorization"), "Bearer ")
		computerID, err := service.DeviceOf(request.Context(), token)
		if err != nil {
			writer.WriteHeader(http.StatusUnauthorized)
			return
		}
		socket, err := websocket.Accept(writer, request, nil)
		if err != nil {
			return
		}
		service.ServeDevice(request.Context(), computerID, websocket.NetConn(request.Context(), socket, websocket.MessageBinary))
	})
}

func fakeRuntime(t *testing.T) (string, string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the fake runtime is a shell script")
	}
	folder := t.TempDir()
	marker := filepath.Join(folder, "ran")
	script := filepath.Join(folder, "fake-docker")
	os.WriteFile(script, []byte("#!/bin/sh\necho \"$*\" >> "+marker+"\necho ready\n"), 0o755)
	return script, marker
}

func newHostKey(t *testing.T) ssh.Signer {
	t.Helper()
	hostKey, err := device.LoadHostKey(filepath.Join(t.TempDir(), "device.key"))
	if err != nil {
		t.Fatalf("host key: %v", err)
	}
	return hostKey
}

func startDevice(t *testing.T, server string, created api.DeviceComputer, runtimePath string, connected chan bool, hostKey ssh.Signer) context.CancelFunc {
	t.Helper()
	agent, err := device.NewAgent(device.Link{Server: server, Token: created.Token, ServerKey: created.ServerKey}, hostKey, runtimePath, func(up bool) {
		if up {
			connected <- true
		}
	})
	if err != nil {
		t.Fatalf("new agent: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	go agent.Run(ctx)
	return cancel
}

func waitForDevice(t *testing.T, connected chan bool) {
	t.Helper()
	select {
	case <-connected:
	case <-time.After(5 * time.Second):
		t.Fatal("the device never connected")
	}
}

func TestADeviceRunsTheServersContainerCommandsOverItsOwnConnection(t *testing.T) {
	test := newFixture(t, "docker")
	ctx := context.Background()
	runtimePath, marker := fakeRuntime(t)
	hostKey := newHostKey(t)
	created, err := test.service.CreateDevice(ctx, api.CreateDeviceRequest{Name: "Laptop", HostKey: device.PublicKey(hostKey)})
	if err != nil {
		t.Fatalf("create device: %v", err)
	}
	if check, _ := test.service.Check(ctx, created.Computer.ID); check.Online || !strings.Contains(check.Message, "isn't connected") {
		t.Fatalf("expected the device to be offline before it connects, got %+v", check)
	}
	endpoint := httptest.NewServer(deviceEndpoint(test.service))
	defer endpoint.Close()
	connected := make(chan bool, 4)

	stopDevice := startDevice(t, endpoint.URL, created, runtimePath, connected, hostKey)
	defer stopDevice()
	waitForDevice(t, connected)
	check, err := test.service.Check(ctx, created.Computer.ID)

	if err != nil || !check.Online {
		t.Fatalf("expected the device to be online, got %+v, %v", check, err)
	}
	ran, _ := os.ReadFile(marker)
	if !slices.Contains(strings.Split(string(ran), "\n"), "info") {
		t.Fatalf("expected the device to run `docker info` with its own runtime, got %q", ran)
	}
}

func TestADeviceWithAWrongKeyIsRefused(t *testing.T) {
	test := newFixture(t, "docker")
	ctx := context.Background()
	runtimePath, marker := fakeRuntime(t)
	pairedKey := newHostKey(t)
	created, _ := test.service.CreateDevice(ctx, api.CreateDeviceRequest{Name: "Laptop", HostKey: device.PublicKey(pairedKey)})
	endpoint := httptest.NewServer(deviceEndpoint(test.service))
	defer endpoint.Close()
	connected := make(chan bool, 4)

	stopDevice := startDevice(t, endpoint.URL, created, runtimePath, connected, newHostKey(t))
	defer stopDevice()
	waitForDevice(t, connected)
	check, _ := test.service.Check(ctx, created.Computer.ID)

	if check.Online {
		t.Fatal("expected a device with another key to be refused")
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("expected nothing to run on the device")
	}
}

func TestRemovingADeviceForgetsItsToken(t *testing.T) {
	test := newFixture(t, "docker")
	ctx := context.Background()
	created, _ := test.service.CreateDevice(ctx, api.CreateDeviceRequest{Name: "Laptop", HostKey: device.PublicKey(newHostKey(t))})

	if err := test.service.Delete(ctx, created.Computer.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}

	if _, err := test.service.DeviceOf(ctx, created.Token); err == nil {
		t.Fatal("expected the token to stop working")
	}
}

func TestADeviceWithoutDockerSaysSo(t *testing.T) {
	test := newFixture(t, "docker")
	ctx := context.Background()
	hostKey := newHostKey(t)
	created, _ := test.service.CreateDevice(ctx, api.CreateDeviceRequest{Name: "Laptop", HostKey: device.PublicKey(hostKey)})
	endpoint := httptest.NewServer(deviceEndpoint(test.service))
	defer endpoint.Close()
	connected := make(chan bool, 4)

	stopDevice := startDevice(t, endpoint.URL, created, filepath.Join(t.TempDir(), "docker"), connected, hostKey)
	defer stopDevice()
	waitForDevice(t, connected)
	check, _ := test.service.Check(ctx, created.Computer.ID)

	if check.Online || check.Message != "Docker is not installed on that device. Install it there, then try again." {
		t.Fatalf("expected a clear message, got %+v", check)
	}
}
