import { type ReactNode, type RefObject, useRef } from "react";

import { Alert } from "../Alert/Alert";
import { Button } from "../Button/Button";
import { Dialog } from "../Dialog/Dialog";
import { DialogClose } from "../Dialog/DialogClose";
import { DialogContent } from "../Dialog/DialogContent";
import { DialogDescription } from "../Dialog/DialogDescription";
import { DialogFooter } from "../Dialog/DialogFooter";
import { DialogHeader } from "../Dialog/DialogHeader";
import { DialogTitle } from "../Dialog/DialogTitle";
import { DialogTrigger } from "../Dialog/DialogTrigger";
import { useConfirm } from "./useConfirm";

export type ConfirmDialogProps = {
  /** The Button that opens the question. The focus returns to it at the end. */
  trigger: ReactNode;
  /** The question, with the name of what it is about. */
  title: string;
  /** What is lost, and for whom. */
  description: string;
  /** The action in one or two words, not "Yes". */
  confirmLabel: string;
  /** Says that the action is running, for screen reader users. */
  confirmingLabel: string;
  cancelLabel: string;
  /** Shown when `onConfirm` fails. People can then try again or cancel. */
  failedLabel: string;
  /**
   * The dialog waits for it to end, and closes if it worked. When the page changes
   * after the action, such as a row that goes, wait for that too.
   */
  onConfirm: () => Promise<void>;
  /**
   * Where the focus goes when the action removes `trigger` from the page, such as
   * the title of the list, with `tabIndex={-1}`.
   */
  focusAfterRemoval?: RefObject<HTMLElement | null>;
};

/** A question before an action that cannot be undone. */
export function ConfirmDialog({
  trigger,
  title,
  description,
  confirmLabel,
  confirmingLabel,
  cancelLabel,
  failedLabel,
  onConfirm,
  focusAfterRemoval,
}: ConfirmDialogProps) {
  const { open, running, failed, setOpen, confirm } = useConfirm(onConfirm);
  const triggerRef = useRef<HTMLButtonElement>(null);

  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <DialogTrigger ref={triggerRef}>{trigger}</DialogTrigger>
      <DialogContent
        role="alertdialog"
        size="sm"
        className="wrap-anywhere"
        onCloseAutoFocus={(event) => {
          if (triggerRef.current !== null || focusAfterRemoval === undefined) return;
          event.preventDefault();
          focusAfterRemoval.current?.focus();
        }}
      >
        <DialogHeader>
          <DialogTitle>{title}</DialogTitle>
          <DialogDescription>{description}</DialogDescription>
        </DialogHeader>
        {failed && <Alert variant="danger" title={failedLabel} />}
        {/* Cancel comes first, so it has the focus when the dialog opens. */}
        <DialogFooter>
          <DialogClose>
            {/* Not `disabled`, which would drop the focus if it is on this button. */}
            <Button variant="soft" aria-disabled={running}>
              {cancelLabel}
            </Button>
          </DialogClose>
          <Button
            variant="danger"
            loading={running}
            loadingLabel={confirmingLabel}
            // A double click must not repeat an action that fails at once.
            onClick={(event) => {
              if (event.detail <= 1) void confirm();
            }}
          >
            {confirmLabel}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
