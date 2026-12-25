import { AddMachineDialog } from "~/features/computers/add-machine-dialog";
import { ComputerList } from "~/features/computers/computer-list";
import { DeleteComputerDialog } from "~/features/computers/delete-computer-dialog";
import { ImageUpdateDialog } from "~/features/computers/image-update-dialog";
import { NewComputerDialog } from "~/features/computers/new-computer-dialog";
import { RenamePCDialog } from "~/features/computers/rename-pc-dialog";
import { ResizeComputerDialog } from "~/features/computers/resize-computer-dialog";
import { StandaloneDialog } from "~/features/computers/standalone-dialog";

export function ComputersPage() {
  return (
    <>
      <ComputerList />
      <AddMachineDialog />
      <NewComputerDialog />
      <RenamePCDialog />
      <ResizeComputerDialog />
      <StandaloneDialog />
      <ImageUpdateDialog />
      <DeleteComputerDialog />
    </>
  );
}
