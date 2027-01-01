import { useEffect, useState } from "react";

import {
  type Answer,
  askCode,
  checkCode,
  chooseName,
  endSession,
  readAccount,
} from "../api/account";

export type Step = "loading" | "unreachable" | "email" | "code" | "name" | "done";

const UNAVAILABLE = "The server does not answer. Try again in a moment.";

/** What each status means, for the steps that have something to say about it. */
const REFUSALS: Partial<Record<Step, Record<number, string>>> = {
  email: {
    400: "This is not an email address. Write one like ada@example.com.",
    429: "Too many codes were asked for. Try again in an hour.",
    502: "The email could not be sent. Try again in a moment.",
  },
  code: { 403: "This code does not work. Check it, or ask for a new one." },
  name: {
    400: "Use 1 to 32 letters without accents, digits, - or _, and start with a letter or a digit.",
    409: "Someone already has this name. Choose another one.",
  },
};

/** The steps to sign in, and what the person sees at each one. */
export function useSignIn() {
  const [step, setStep] = useState<Step>("loading");
  const [email, setEmail] = useState("");
  const [username, setUsername] = useState("");
  const [error, setError] = useState("");
  const [isBusy, setIsBusy] = useState(false);

  const goTo = (next: Step, reason = "") => {
    setStep(next);
    setError(reason);
  };

  const showAccount = (answer: Answer) => {
    setUsername(answer.username ?? "");
    if (answer.status === 200) goTo("done");
    else goTo(answer.status === 401 ? "email" : "unreachable");
  };

  useEffect(() => {
    void readAccount().then(showAccount);
  }, []);

  /** Sends a request, then goes on with its answer or says why it was refused. */
  const send = async (request: Promise<Answer>, onSuccess: (answer: Answer) => void) => {
    setIsBusy(true);
    const answer = await request;
    setIsBusy(false);
    if (answer.status === 200 || answer.status === 204) onSuccess(answer);
    else if (step === "name" && answer.status === 403)
      goTo("email", "This took too long. Ask for a new code.");
    else setError(REFUSALS[step]?.[answer.status] ?? UNAVAILABLE);
  };

  return {
    step,
    email,
    username,
    error,
    isBusy,
    retry: () => {
      goTo("loading");
      void readAccount().then(showAccount);
    },
    sendEmail: (address: string) => {
      setEmail(address);
      void send(askCode(address), () => {
        goTo("code");
      });
    },
    sendCode: (code: string) => {
      void send(checkCode(code), (answer) => {
        if (answer.username === undefined) goTo("name");
        else showAccount(answer);
      });
    },
    sendName: (name: string) => {
      void send(chooseName(name), showAccount);
    },
    signOut: () => {
      void send(endSession(), () => {
        goTo("email");
      });
    },
    /** Someone who reloaded the page already has a code. */
    typeCode: () => {
      goTo("code");
    },
    askAgain: () => {
      goTo("email");
    },
  };
}
