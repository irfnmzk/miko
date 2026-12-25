package fleet

import (
	"context"
	"fmt"

	"github.com/irfnmzk/miko/internal/computer"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	capacityShare = 0.8
	roomTolerance = 0.001
)

func usable(machine store.Machine) computer.Capacity {
	return computer.Capacity{CPUs: machine.CPUs * capacityShare, MemoryMB: int(float64(machine.MemoryMB) * capacityShare)}
}

func (service *Service) Room(ctx context.Context, machine store.Machine, exceptComputerID string) (computer.Capacity, error) {
	records, err := service.options.Store.ComputersOnMachine(ctx, machine.ID)
	if err != nil {
		return computer.Capacity{}, err
	}
	room := usable(machine)
	for _, record := range records {
		if record.Released() || record.ID == exceptComputerID {
			continue
		}
		room.CPUs -= record.CPUs
		room.MemoryMB -= record.MemoryMB
	}
	room.CPUs = max(room.CPUs, 0)
	room.MemoryMB = max(room.MemoryMB, 0)
	return room, nil
}

func (service *Service) checkRoom(ctx context.Context, machine store.Machine, exceptComputerID string, cpus float64, memoryMB int) error {
	if machine.ID == store.CloudMachineID {
		return nil
	}
	if machine.CPUs <= 0 || machine.MemoryMB <= 0 {
		return problem.New(fmt.Sprintf("miko doesn't know how big %s is yet. Open Settings → Computers so it checks the machine, then try again.", machine.Name))
	}
	room, err := service.Room(ctx, machine, exceptComputerID)
	if err != nil {
		return err
	}
	if cpus > room.CPUs+roomTolerance || memoryMB > room.MemoryMB {
		return problem.New(fmt.Sprintf("%s has room for at most %s more; computers can use up to 80%% of a machine.", machine.Name, LimitsText(roundDown(room.CPUs), room.MemoryMB)))
	}
	return nil
}

func roundDown(cpus float64) float64 {
	return float64(int(cpus*10)) / 10
}
