import type { Labels } from "../lib/labels";
import type { TodayInfo } from "../lib/types";
import { CheckIcon, CopyIcon } from "./icons";

interface DateDisplayProps {
  today: TodayInfo;
  labels: Labels;
  copied: boolean;
  onCopy(): void;
}

export function DateDisplay({
  today,
  labels,
  copied,
  onCopy,
}: DateDisplayProps) {
  return (
    <section className="today" aria-label={labels.today}>
      <div className="today__top">
        <span className="today__eyebrow">
          <span className="today__weekday">{today.gregorian_formatted}</span>
        </span>
        <button
          type="button"
          className={`copy-button${copied ? " is-copied" : ""}`}
          onClick={onCopy}
          title={labels.copyTitle}
          aria-label={labels.copyTitle}
        >
          {copied ? <CheckIcon size={16} /> : <CopyIcon size={16} />}
          <span>{copied ? labels.copied : labels.copy}</span>
        </button>
      </div>
      <h1 className="today__date">{today.formatted}</h1>
      <div className="today__rule" aria-hidden="true" />
    </section>
  );
}
