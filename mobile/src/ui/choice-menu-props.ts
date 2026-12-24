export interface Choice {
  id: string;
  label: string;
  selected: boolean;
}

export interface ChoiceMenuProps {
  label: string;
  value: string;
  choices: Choice[];
  onChoose: (id: string) => void;
  isLast?: boolean;
}
