import { compile } from "@mdx-js/mdx";
import GithubSlugger from "github-slugger";
import type { Element, Nodes, Root } from "hast";
import remarkGfm from "remark-gfm";
import type { Plugin } from "vite";
import { parse } from "yaml";

type Heading = { id: string; title: string };

const textOf = (node: Nodes): string => {
  if (node.type === "text") return node.value;
  return "children" in node ? node.children.map(textOf).join("") : "";
};

/** Every node of the page, in the order of the text. */
function* walk(node: Nodes): Generator<Nodes> {
  yield node;
  if ("children" in node) for (const child of node.children) yield* walk(child);
}

const ONLY_COMMENTS = /^\s*(?:<!--(?:(?!-->)[\s\S])*-->\s*)*$/;

/** What GitHub shows and these docs do not. Refused, or it would vanish without a word. */
function refuse(node: Nodes) {
  if (node.type === "raw" && !ONLY_COMMENTS.test(node.value)) {
    throw new Error(`HTML is not supported: ${node.value}`);
  }
  if (node.type !== "element") return;
  if (node.tagName === "img") throw new Error("Images are not supported");
  if (node.tagName === "blockquote" && textOf(node).trimStart().startsWith("[!")) {
    throw new Error("Alerts are not supported. Start the quote with a few bold words");
  }
}

/** Gives an anchor to every heading, and lists the main ones in `headings`. */
function anchors(headings: Heading[]) {
  return () => (tree: Root) => {
    const slugger = new GithubSlugger();
    const isHeading = (node: Nodes): node is Element =>
      node.type === "element" && /^h[1-6]$/.test(node.tagName);
    for (const node of walk(tree)) {
      refuse(node);
      if (!isHeading(node)) continue;
      const title = textOf(node);
      if (title.trim() === "") throw new Error("A heading has no text");
      // Footnotes come with a heading that already has its own.
      const id = typeof node.properties.id === "string" ? node.properties.id : slugger.slug(title);
      node.properties.id = id;
      if (node.tagName === "h2") headings.push({ id, title });
    }
  };
}

/** Splits the file into the YAML between the two "---" at the top, and the text. */
function split(source: string) {
  const text = source.replace(/^\uFEFF/, "").replaceAll("\r\n", "\n");
  const [, top = "", body = ""] = /^---\n([\s\S]*?)\n---[ \t]*(?:\n([\s\S]*))?$/.exec(text) ?? [];
  return { fields: (parse(top) ?? {}) as Record<string, unknown>, body };
}

/** Turns a Markdown file into a React component, with its title and its headings. */
export const markdown: Plugin = {
  name: "mikoshi-markdown",
  enforce: "pre",
  async transform(source, id) {
    if (!id.endsWith(".md")) return null;
    const { fields, body } = split(source);
    for (const name of ["title", "description"]) {
      if (typeof fields[name] !== "string") {
        this.error(`${id} needs a ${name} between two "---" lines at the top`);
      }
    }
    const headings: Heading[] = [];
    const page = await compile(body, {
      format: "md",
      remarkPlugins: [remarkGfm],
      rehypePlugins: [anchors(headings)],
    });
    const { title, description, editUrl } = fields;
    const info = { title, description, editUrl, headings };
    return { code: `${String(page)}\nexport const info = ${JSON.stringify(info)};\n`, map: null };
  },
};
