import type { Character, PetStatus } from "../types";

type Props = {
  label: string;
  character: Character | null;
  status: PetStatus | null;
};

export function PetView({ label, character, status }: Props) {
  const body =
    character && status
      ? `${character} is ${status}`
      : character
      ? `${character} is waiting...`
      : "no character yet";
  return (
    <div className="pet-view">
      <div className="pet-view__label">{label}</div>
      <div className="pet-view__body">{body}</div>
    </div>
  );
}
