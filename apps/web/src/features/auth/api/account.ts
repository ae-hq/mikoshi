/** What the server answers. The status is 0 when nothing readable came back. */
export type Answer = { status: number; username?: string };

async function call(path: string, options?: RequestInit): Promise<Answer> {
  try {
    const response = await fetch(path, options);
    if (response.status !== 200) return { status: response.status };
    const { username } = (await response.json()) as { username?: string };
    return { status: 200, username };
  } catch {
    return { status: 0 };
  }
}

const post = (path: string, body: object) =>
  call(path, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });

export const readAccount = () => call("/api/me");
export const askCode = (email: string) => post("/api/sign-in", { email });
export const checkCode = (code: string) => post("/api/sign-in/code", { code });
export const chooseName = (username: string) => post("/api/sign-in/name", { username });
export const endSession = () => call("/api/sign-out", { method: "POST" });
