import { cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test, vi } from "vitest";

import { SignInPage } from "./SignInPage";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

/** Answers the requests in this order, and returns what was sent. */
function serve(...answers: (readonly [status: number, body?: object] | "offline")[]) {
  const sent: string[] = [];
  vi.stubGlobal("fetch", (path: string, options?: RequestInit) => {
    const body = typeof options?.body === "string" ? ` ${options.body}` : "";
    sent.push(`${options?.method ?? "GET"} ${path}${body}`);
    const answer = answers.shift();
    if (answer === undefined || answer === "offline") return Promise.reject(new TypeError());
    const [status, content] = answer;
    return Promise.resolve(new Response(content && JSON.stringify(content), { status }));
  });
  return sent;
}

const title = () => screen.getByRole("heading", { level: 1 }).textContent.trim();

async function answer(label: string, value: string, button: string) {
  const user = userEvent.setup();
  const field = await screen.findByLabelText(label);
  await waitFor(() => {
    expect(document.activeElement).toBe(field);
  });
  await user.clear(field);
  await user.type(field, value);
  await user.click(screen.getByRole("button", { name: button }));
}

test("signs in someone new, then signs them out", async () => {
  const sent = serve([401], [204], [200, {}], [200, { username: "ada" }], [204]);
  render(<SignInPage />);

  await answer("Email address", "ada@example.com", "Send the code");
  await screen.findByText(/sent to ada@example\.com/);
  expect(title()).toBe("Check your inbox");
  await answer("Code", "1234 5678", "Sign in");
  await answer("Name", "ada", "Create my account");

  const text = await screen.findByText(/signed in as ada/);
  await waitFor(() => {
    expect(document.activeElement).toBe(text);
  });
  expect(document.title).toBe("You are signed in - Mikoshi");
  await userEvent.setup().click(screen.getByRole("button", { name: "Sign out" }));
  await screen.findByLabelText("Email address");

  expect(sent).toEqual([
    "GET /api/me",
    'POST /api/sign-in {"email":"ada@example.com"}',
    'POST /api/sign-in/code {"code":"1234 5678"}',
    'POST /api/sign-in/name {"username":"ada"}',
    "POST /api/sign-out",
  ]);
});

test("does not ask the name of someone who has an account", async () => {
  serve([401], [204], [200, { username: "ada" }]);
  render(<SignInPage />);
  await answer("Email address", "ada@example.com", "Send the code");
  await answer("Code", "12345678", "Sign in");
  await screen.findByText(/signed in as ada/);
});

test("knows who is signed in when the page opens", async () => {
  serve([200, { username: "ada" }]);
  render(<SignInPage />);
  await screen.findByText(/signed in as ada/);
});

test("says what to do after a wrong code, and keeps the address for a new one", async () => {
  serve([401], [204], [403], [204]);
  render(<SignInPage />);
  await answer("Email address", "ada@example.com", "Send the code");
  await answer("Code", "00000000", "Sign in");
  await screen.findByText("This code does not work. Check it, or ask for a new one.");

  await userEvent.setup().click(screen.getByRole("button", { name: "Ask for a new code" }));
  expect(screen.getByLabelText<HTMLInputElement>("Email address").value).toBe("ada@example.com");
  expect(screen.queryByText(/does not work/)).toBeNull();
});

test("lets someone who reloaded the page type their code", async () => {
  serve([401], [200, { username: "ada" }]);
  render(<SignInPage />);
  await userEvent.setup().click(await screen.findByRole("button", { name: "I have a code" }));
  await answer("Code", "12345678", "Sign in");
  await screen.findByText(/signed in as ada/);
});

test.each([
  [400, /not an email address/],
  [429, /Try again in an hour/],
  [502, /could not be sent/],
  [503, /does not answer/],
  ["offline", /does not answer/],
] as const)("explains the answer %s to an address", async (status, message) => {
  serve([401], status === "offline" ? status : [status]);
  render(<SignInPage />);
  await answer("Email address", "ada@example.com", "Send the code");
  await screen.findByText(message);
});

test("asks for another name when it is taken, and for a new code when it is too late", async () => {
  serve([401], [204], [200, {}], [409], [403]);
  render(<SignInPage />);
  await answer("Email address", "ada@example.com", "Send the code");
  await answer("Code", "12345678", "Sign in");
  await answer("Name", "bob", "Create my account");
  await screen.findByText(/already has this name/);
  await userEvent.setup().click(screen.getByRole("button", { name: "Create my account" }));
  await screen.findByText(/took too long/);
  expect(title()).toBe("Sign in by email");
});

test("tries again when the server was not there", async () => {
  serve("offline", [401]);
  render(<SignInPage />);
  await userEvent.setup().click(await screen.findByRole("button", { name: "Try again" }));
  await screen.findByLabelText("Email address");
});
