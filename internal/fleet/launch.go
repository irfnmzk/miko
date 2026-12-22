package fleet

import (
	"fmt"
	"strings"
)

type launchSettings struct {
	name     string
	volume   string
	server   string
	token    string
	image    string
	cpus     float64
	memoryMB int
}

func (launch launchSettings) docker() string {
	return launch.run("docker")
}

func (launch launchSettings) podman() string {
	return launch.run("podman")
}

func (launch launchSettings) run(runtime string) string {
	lines := []string{
		runtime + " run --detach --restart unless-stopped",
		"--name " + ContainerName(launch.name),
		"--hostname miko-computer",
		"--shm-size 1g",
		fmt.Sprintf("--cpus %g --memory %s", launch.cpus, memoryFlag(launch.memoryMB)),
		"--env MIKO_SERVER=" + launch.server,
	}
	if launch.token != "" {
		lines = append(lines, "--env MIKO_JOIN_TOKEN="+launch.token)
	}
	lines = append(lines, "--volume "+launch.volume+":/home/miko", launch.image)
	return strings.Join(lines, " \\\n  ")
}

func memoryFlag(memoryMB int) string {
	if memoryMB%1024 == 0 {
		return fmt.Sprintf("%dg", memoryMB/1024)
	}
	return fmt.Sprintf("%dm", memoryMB)
}

func (launch launchSettings) kubernetes() string {
	name := ContainerName(launch.name)
	return fmt.Sprintf(`apiVersion: apps/v1
kind: StatefulSet
metadata:
  name: %[1]s
spec:
  serviceName: %[1]s
  replicas: 1
  selector:
    matchLabels:
      app: %[1]s
  template:
    metadata:
      labels:
        app: %[1]s
    spec:
      hostname: miko-computer
      securityContext:
        fsGroup: 1000
      containers:
        - name: computer
          image: %[2]s
          env:
            - name: MIKO_SERVER
              value: %[3]s
            - name: MIKO_JOIN_TOKEN
              value: %[4]s
          resources:
            limits:
              cpu: "%[5]g"
              memory: %[6]dMi
          volumeMounts:
            - name: home
              mountPath: /home/miko
            - name: shared-memory
              mountPath: /dev/shm
      volumes:
        - name: shared-memory
          emptyDir:
            medium: Memory
            sizeLimit: 1Gi
  volumeClaimTemplates:
    - metadata:
        name: home
      spec:
        accessModes: ["ReadWriteOnce"]
        resources:
          requests:
            storage: 20Gi
`, name, launch.image, launch.server, launch.token, launch.cpus, launch.memoryMB)
}
