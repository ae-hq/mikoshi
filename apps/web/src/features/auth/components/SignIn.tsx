import {
  AgentFigure,
  type AgentFigureProps,
  Button,
  ErrorState,
  LoadingState,
  TitleBlock,
} from "@mikoshi/ui";
import { useEffect } from "react";

import { useSignIn } from "../hooks/useSignIn";
import { SignedIn } from "./SignedIn";
import { StepForm } from "./StepForm";

/** The title of each step, and the rabbit that stands on it. */
const SCENES = {
  email: { lines: ["Sign in", "by email"], mood: "ready", pose: "wave" },
  code: { lines: ["Check", "your inbox"], mood: "waiting", pose: "sit" },
  name: { lines: ["Choose", "your name"], mood: "listening", pose: "stand" },
  done: { lines: ["You are", "signed in"], mood: "answered", pose: "cheer" },
} satisfies Record<string, { lines: string[] } & Pick<AgentFigureProps, "mood" | "pose">>;

export function SignIn() {
  const signIn = useSignIn();
  const { step, email, username, error, isBusy } = signIn;
  const scene = step === "loading" || step === "unreachable" ? undefined : SCENES[step];

  useEffect(() => {
    document.title = `${scene?.lines.join(" ") ?? "Sign in"} - Mikoshi`;
  }, [scene]);

  if (step === "loading") return <LoadingState agent="claude" label="Opening the page" />;
  if (scene === undefined) {
    return (
      <ErrorState
        titleAs="h1"
        title="The server does not answer"
        description="Check your connection, then try again."
        action={
          <Button variant="secondary" onClick={signIn.retry}>
            Try again
          </Button>
        }
      />
    );
  }

  const shared = { error, isBusy };
  return (
    <div className="flex flex-col gap-10">
      <TitleBlock
        lines={scene.lines}
        figure={<AgentFigure agent="claude" mood={scene.mood} pose={scene.pose} facing="left" />}
      />
      <div className="w-full max-w-lg">
        {step === "email" && (
          <StepForm
            key={step}
            {...shared}
            label="Email address"
            help="We send you a code. You need no password, and no account yet."
            type="email"
            autoComplete="email"
            defaultValue={email}
            submitLabel="Send the code"
            busyLabel="Sending the code"
            onSubmit={signIn.sendEmail}
            secondAction={
              <Button variant="secondary" disabled={isBusy} onClick={signIn.typeCode}>
                I have a code
              </Button>
            }
          />
        )}
        {step === "code" && (
          <StepForm
            key={step}
            {...shared}
            label="Code"
            help={`The 8 digits that we sent ${email === "" ? "to your address" : `to ${email}`}. They work for 10 minutes, in this browser only.`}
            inputMode="numeric"
            autoComplete="one-time-code"
            submitLabel="Sign in"
            busyLabel="Checking the code"
            onSubmit={signIn.sendCode}
            secondAction={
              <Button variant="secondary" disabled={isBusy} onClick={signIn.askAgain}>
                Ask for a new code
              </Button>
            }
          />
        )}
        {step === "name" && (
          <StepForm
            key={step}
            {...shared}
            label="Name"
            help="Your teammates will type it to ask your agent something. You cannot change it yet."
            autoComplete="username"
            autoCapitalize="none"
            spellCheck={false}
            maxLength={32}
            submitLabel="Create my account"
            busyLabel="Creating your account"
            onSubmit={signIn.sendName}
          />
        )}
        {step === "done" && <SignedIn {...shared} username={username} onSignOut={signIn.signOut} />}
      </div>
    </div>
  );
}
