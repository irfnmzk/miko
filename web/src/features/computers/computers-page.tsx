import { AddComputerDialog } from "~/features/computers/add-computer-dialog";
import { ComputerList } from "~/features/computers/computer-list";

export function ComputersPage() {
  return (
    <>
      <ComputerList />
      <AddComputerDialog />
    </>
  );
}
