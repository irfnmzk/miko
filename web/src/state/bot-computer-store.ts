import { create } from "zustand";

export const useBotComputerStore = create<{ openBotId: string | null; control: boolean }>(() => ({
  openBotId: null,
  control: false,
}));

export function openBotComputer(botId: string, control = false) {
  useBotComputerStore.setState({ openBotId: botId, control });
}

export function closeBotComputer() {
  useBotComputerStore.setState({ openBotId: null, control: false });
}

export function setBotComputerControl(control: boolean) {
  useBotComputerStore.setState({ control });
}
