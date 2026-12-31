import { useEffect, useRef, useState } from "react";

/** How long the result of a copy stays on screen, in milliseconds. */
const SHOWN_FOR = 2000;

export type CopyResult = "copied" | "failed" | null;

/** Copies a text, and says for a moment whether it worked. */
export function useCopy(text: string) {
  const [result, setResult] = useState<CopyResult>(null);
  const timer = useRef(0);

  useEffect(
    () => () => {
      clearTimeout(timer.current);
    },
    [],
  );

  const copy = async () => {
    let next: CopyResult = "copied";
    try {
      // Browsers refuse without permission, and have no clipboard on plain HTTP.
      await navigator.clipboard.writeText(text);
    } catch {
      next = "failed";
    }
    setResult(next);
    clearTimeout(timer.current);
    timer.current = window.setTimeout(() => {
      setResult(null);
    }, SHOWN_FOR);
  };

  return { result, copy };
}
