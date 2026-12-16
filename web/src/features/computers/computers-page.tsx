import { AddMachineDialog } from "~/features/computers/add-machine-dialog";
import { ComputerList } from "~/features/computers/computer-list";
import { MachineList } from "~/features/computers/machine-list";
import { NewComputerDialog } from "~/features/computers/new-computer-dialog";
import { ResizeComputerDialog } from "~/features/computers/resize-computer-dialog";
import { StandaloneDialog } from "~/features/computers/standalone-dialog";

export function ComputersPage() {
  return (
    <>
      <MachineList />
      <ComputerList />
      <AddMachineDialog />
      <NewComputerDialog />
      <ResizeComputerDialog />
      <StandaloneDialog />
    </>
  );
}
