import { useId } from "react";

import { cn } from "../../lib/cn";
import { AgentHead } from "../AgentHead/AgentHead";
import { Input, type InputProps } from "../Input/Input";

export type FieldProps = Omit<InputProps, "aria-label" | "aria-labelledby"> & {
  label: string;
  /** What to write, said before people make a mistake. */
  help?: string;
  /** What is wrong and how to fix it. Nothing or an empty text means that all is well. */
  error?: string;
};

/** An Input with its label, a help text and an error. Every other prop goes to the Input. */
export function Field({ label, help, error, id, className, ...props }: FieldProps) {
  const ownId = useId();
  const inputId = id ?? ownId;
  const helpId = `${inputId}-help`;
  const errorId = `${inputId}-error`;

  const hasHelp = help !== undefined && help !== "";
  const hasError = error !== undefined && error !== "";
  const descriptions = [props["aria-describedby"], hasHelp && helpId, hasError && errorId];

  return (
    <div className={cn("w-full min-w-0 text-sm wrap-anywhere text-foreground", className)}>
      <label htmlFor={inputId} className="block pb-1.5">
        {label}
      </label>
      <Input
        {...props}
        id={inputId}
        aria-invalid={hasError ? true : props["aria-invalid"]}
        aria-describedby={descriptions.filter(Boolean).join(" ") || undefined}
      />
      {hasHelp && (
        <p id={helpId} className="pt-1.5">
          {help}
        </p>
      )}
      {/* Always on the page, because screen readers only announce what changes inside. */}
      <div aria-live="polite">
        {hasError && (
          <p id={errorId} className="flex items-center gap-2 solid px-3 py-2">
            <AgentHead mood="failed" size="sm" />
            <span className="min-w-0">{error}</span>
          </p>
        )}
      </div>
    </div>
  );
}
