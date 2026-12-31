import { expect, test } from "vitest";

import { markdown } from "./markdown.ts";

type Transform = (
  this: { error: (message: string) => never },
  source: string,
  id: string,
) => unknown;

/** Compiles a page as Vite does. */
async function compile(body: string, top = "title: A title\ndescription: A description") {
  const context = {
    error: (message: string) => {
      throw new Error(message);
    },
  };
  const transform = markdown.transform as Transform;
  const result = await transform.call(context, `---\n${top}\n---\n${body}`, "page.md");
  const { code } = result as { code: string };
  const [, info = ""] = /\nexport const info = (.*);\n$/.exec(code) ?? [];
  return JSON.parse(info) as { title: string; description: string; headings: { id: string }[] };
}

test("reads the title and the description as YAML", async () => {
  const page = await compile("Text", 'title: "Teams: how"\ndescription: >\n  A long\n  text');
  expect(page.title).toBe("Teams: how");
  expect(page.description.trim()).toBe("A long text");
});

test("accepts a file saved on Windows", async () => {
  const page = await compile("\r\n## A part\r\n", "title: A\r\ndescription: B\r");
  expect(page.headings).toEqual([{ id: "a-part", title: "A part" }]);
});

test("gives every heading the anchor that GitHub gives it", async () => {
  const { headings } = await compile(
    "> ### Same\n\n## Same\n\n## `mikoshi use`\n\n## GET /version",
  );
  expect(headings.map(({ id }) => id)).toEqual(["same-1", "mikoshi-use", "get-version"]);
});

test.each([
  ["a missing title", "Text", "description: B", /needs a title/],
  ["HTML", "One<br>two", undefined, /HTML is not supported/],
  ["HTML after a comment", "<!-- note --><b>Important</b>", undefined, /HTML is not supported/],
  ["HTML between comments", "<!-- a --><b>B</b><!-- c -->", undefined, /HTML is not supported/],
  ["an image", "![A](./a.png)", undefined, /Images are not supported/],
  ["an alert", "> [!WARNING]\n> Careful.", undefined, /Alerts are not supported/],
  ["a heading without text", "##\n\n## Real", undefined, /A heading has no text/],
])("refuses %s instead of showing a wrong page", async (_name, body, top, message) => {
  await expect(compile(body, top)).rejects.toThrow(message);
});

test("ignores comments", async () => {
  await expect(compile("<!-- Generated. Do not edit. -->\n\nText")).resolves.toBeDefined();
});
