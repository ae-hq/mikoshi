import { Alert, Button, ButtonLink, ButtonRow } from "@mikoshi/ui";
import { useEffect, useRef } from "react";

type SignedInProps = {
  username: string;
  error: string;
  isBusy: boolean;
  onSignOut: () => void;
};

export function SignedIn({ username, error, isBusy, onSignOut }: SignedInProps) {
  const textRef = useRef<HTMLParagraphElement>(null);

  // The form that had the focus is gone, and screen readers read what gets it.
  useEffect(() => {
    textRef.current?.focus();
  }, []);

  return (
    <div className="flex flex-col gap-6">
      <p ref={textRef} tabIndex={-1} className="text-lg wrap-anywhere outline-none">
        You are signed in as {username}. There is nothing else to do here yet.
      </p>
      {error !== "" && <Alert variant="danger" title={error} />}
      <ButtonRow>
        <Button loading={isBusy} loadingLabel="Signing out" onClick={onSignOut}>
          Sign out
        </Button>
        <ButtonLink variant="secondary" href="/">
          Go to the home page
        </ButtonLink>
      </ButtonRow>
    </div>
  );
}
