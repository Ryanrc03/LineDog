import { ALL_STATUSES } from "../types";
import type { PetStatus } from "../types";

type Props = {
  current: PetStatus | null;
  onChange: (next: PetStatus) => void;
  disabled?: boolean;
};

export function StatusButtons({ current, onChange, disabled }: Props) {
  return (
    <div className="status-buttons">
      {ALL_STATUSES.map((s) => (
        <button
          key={s}
          className={`status-buttons__btn${current === s ? " is-active" : ""}`}
          onClick={() => onChange(s)}
          disabled={disabled}
        >
          {s}
        </button>
      ))}
    </div>
  );
}
