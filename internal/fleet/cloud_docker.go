package fleet

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"
)

const (
	dockerSetupTimeout = 4 * time.Minute
	DockerSetupScript  = `set -e
if ! command -v dockerd >/dev/null 2>&1 || ! command -v docker >/dev/null 2>&1; then
  export DEBIAN_FRONTEND=noninteractive
  apt-get update -qq
  apt-get install -y -qq --no-install-recommends docker.io docker-cli docker-compose docker-buildx fuse-overlayfs iptables >/dev/null
fi
docker info >/dev/null 2>&1 && exit 0
pgrep -x dockerd >/dev/null || setsid dockerd --storage-driver=fuse-overlayfs --group miko >>/var/log/dockerd.log 2>&1 </dev/null &
for attempt in $(seq 1 60); do
  docker info >/dev/null 2>&1 && exit 0
  sleep 0.5
done
tail -n 5 /var/log/dockerd.log >&2
exit 1`
	cloudComputerText = "a whole machine of its own: root through sudo, and Docker with docker compose ready to use"
)

func dockerVolume(containerName string) string {
	return containerName + "-docker"
}

func (service *Service) setUpCloudComputer(ctx context.Context, computerID string) {
	if service.options.Cloud.Setup == nil {
		return
	}
	lock := service.setupLock(computerID)
	lock.Lock()
	defer lock.Unlock()
	opened, err := service.computer(ctx, computerID)
	if err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, dockerSetupTimeout)
	defer cancel()
	if err := service.options.Cloud.Setup(ctx, opened); err != nil {
		log.Printf("set up cloud computer %s: %v", computerID, err)
	}
}

func (service *Service) setupLock(computerID string) *sync.Mutex {
	service.sandboxes.mutex.Lock()
	defer service.sandboxes.mutex.Unlock()
	lock, found := service.sandboxes.setups[computerID]
	if !found {
		lock = &sync.Mutex{}
		service.sandboxes.setups[computerID] = lock
	}
	return lock
}

func cloudDescription(name string) string {
	return fmt.Sprintf("%s on Kiro cloud · %s", name, cloudComputerText)
}
