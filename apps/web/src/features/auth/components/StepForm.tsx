import { Button, ButtonRow, Field, type FieldProps } from "@mikoshi/ui";
import { type ReactNode, useEffect, useRef } from "react";

type StepFormProps = Omit<FieldProps, "name" | "onSubmit" | "ref" | "required"> & {
  submitLabel: string;
  busyLabel: string;
  isBusy: boolean;
  onSubmit: (value: string) => void;
  /** The other thing that people can do at this step. */
  secondAction?: ReactNode;
};

/** One question, and the button that sends its answer. Every other prop goes to the Field. */
export function StepForm({
  submitLabel,
  busyLabel,
  isBusy,
  onSubmit,
  secondAction,
  ...field
}: StepFormProps) {
  const inputRef = useRef<HTMLInputElement>(null);

  // Each step replaces the last one, which had the focus.
  useEffect(() => {
    inputRef.current?.focus();
  }, []);

  return (
    <form
      className="flex flex-col gap-6"
      onSubmit={(event) => {
        event.preventDefault();
        if (inputRef.current !== null) onSubmit(inputRef.current.value);
      }}
    >
      <Field {...field} ref={inputRef} required />
      <ButtonRow>
        <Button type="submit" loading={isBusy} loadingLabel={busyLabel}>
          {submitLabel}
        </Button>
        {secondAction}
      </ButtonRow>
    </form>
  );
}
