package fleet

import (
	"fmt"

	"github.com/irfnmzk/miko/internal/api"
)

func (launch launchSettings) containerUpdate(runtime string) []api.UpdateStep {
	return []api.UpdateStep{
		{Title: "Pull the new image", Command: runtime + " pull " + launch.image},
		{Title: "Remove the old container (its home volume stays)", Command: runtime + " rm --force " + ContainerName(launch.name)},
		{Title: "Start it again on the new image", Command: launch.run(runtime)},
	}
}

func (launch launchSettings) kubernetesUpdate() []api.UpdateStep {
	name := ContainerName(launch.name)
	return []api.UpdateStep{
		{Title: "Switch the StatefulSet to the new image (its home volume stays)", Command: fmt.Sprintf("kubectl set image statefulset/%s computer=%s", name, launch.image)},
	}
}
