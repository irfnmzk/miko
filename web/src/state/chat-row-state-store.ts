import { create } from "zustand";

export interface QuestionRowState {
  selected: string | null;
  writing: boolean;
  draft: string;
}

export interface SecretRowState {
  values: Record<string, string>;
  problem: string | null;
}

interface ChatRowState {
  questions: Record<string, QuestionRowState>;
  secrets: Record<string, SecretRowState>;
  expandedBotMessages: Record<string, true>;
}

export const emptyChoiceQuestion: QuestionRowState = {
  selected: null,
  writing: false,
  draft: "",
};

export const emptyWrittenQuestion: QuestionRowState = {
  selected: null,
  writing: true,
  draft: "",
};

export const emptySecret: SecretRowState = { values: {}, problem: null };

export const useChatRowStateStore = create<ChatRowState>(() => ({
  questions: {},
  secrets: {},
  expandedBotMessages: {},
}));

export function updateQuestionRow(
  itemId: string,
  hasChoices: boolean,
  change: Partial<QuestionRowState>,
) {
  useChatRowStateStore.setState((state) => ({
    questions: {
      ...state.questions,
      [itemId]: {
        ...(state.questions[itemId] ?? (hasChoices ? emptyChoiceQuestion : emptyWrittenQuestion)),
        ...change,
      },
    },
  }));
}

export function clearQuestionRow(itemId: string) {
  useChatRowStateStore.setState((state) => {
    if (!(itemId in state.questions)) return state;
    const questions = { ...state.questions };
    delete questions[itemId];
    return { questions };
  });
}

export function updateSecretRow(itemId: string, change: Partial<SecretRowState>) {
  useChatRowStateStore.setState((state) => ({
    secrets: {
      ...state.secrets,
      [itemId]: { ...(state.secrets[itemId] ?? emptySecret), ...change },
    },
  }));
}

export function clearSecretRow(itemId: string) {
  useChatRowStateStore.setState((state) => {
    if (!(itemId in state.secrets)) return state;
    const secrets = { ...state.secrets };
    delete secrets[itemId];
    return { secrets };
  });
}

export function toggleBotMessageRow(itemId: string) {
  useChatRowStateStore.setState((state) => {
    if (state.expandedBotMessages[itemId] === true) {
      const expandedBotMessages = { ...state.expandedBotMessages };
      delete expandedBotMessages[itemId];
      return { expandedBotMessages };
    }
    return { expandedBotMessages: { ...state.expandedBotMessages, [itemId]: true } };
  });
}
