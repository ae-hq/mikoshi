import { useState } from "react";

type Step = "closed" | "asking" | "running" | "failed";

/** Follows a question from its opening to the end of the action it confirms. */
export function useConfirm(action: () => Promise<void>) {
  const [step, setStep] = useState<Step>("closed");

  const setOpen = (open: boolean) => {
    // People must see how the action ends, so the question stays while it runs.
    if (step !== "running") setStep(open ? "asking" : "closed");
  };

  const confirm = async () => {
    // The button is still there while the dialog closes, and a key held down presses it again.
    if (step === "closed" || step === "running") return;
    setStep("running");
    try {
      await action();
      setStep("closed");
    } catch {
      setStep("failed");
    }
  };

  return {
    open: step !== "closed",
    running: step === "running",
    failed: step === "failed",
    setOpen,
    confirm,
  };
}
