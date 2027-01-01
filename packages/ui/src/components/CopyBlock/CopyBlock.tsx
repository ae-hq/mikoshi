import { cn } from "../../lib/cn";
import { Button } from "../Button/Button";
import { Icon } from "../Icon/Icon";
import { useCopy } from "./useCopy";

export type CopyBlockProps = {
  /** The command or the link to copy, shown as it is. */
  text: string;
  copyLabel: string;
  copiedLabel: string;
  /** Shown when the browser refuses. The text can still be selected by hand. */
  failedLabel: string;
  className?: string;
};

/** A command or a link, with a button to copy it. */
export function CopyBlock({
  text,
  copyLabel,
  copiedLabel,
  failedLabel,
  className,
}: CopyBlockProps) {
  const { result, copy } = useCopy(text);
  const messages = { copied: copiedLabel, failed: failedLabel };
  const message = result === null ? "" : messages[result];
  const icons = { copied: "check", failed: "alert" } as const;

  return (
    <div
      className={cn(
        "flex flex-col items-start gap-3 border-line border-foreground bg-canvas p-4 text-foreground sm:flex-row sm:items-center",
        className,
      )}
    >
      <code className="min-w-0 grow text-left font-mono text-sm wrap-anywhere whitespace-pre-wrap">
        {text}
      </code>
      <Button variant="secondary" size="sm" onClick={() => void copy()}>
        <Icon name={result === null ? "copy" : icons[result]} size="sm" />
        {result === null ? copyLabel : message}
      </Button>
      <span role="status" className="sr-only">
        {message}
      </span>
    </div>
  );
}
