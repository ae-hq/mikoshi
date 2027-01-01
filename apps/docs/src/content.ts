import type { MDXContent } from "mdx/types";

/** What markdown.ts makes of a file of docs/content. */
type Module = {
  info: {
    title: string;
    description: string;
    /** Where to edit the text, when it is not in the file itself. False if it is generated. */
    editUrl?: string | false;
    headings: { id: string; title: string }[];
  };
  default: MDXContent;
};

export type Page = Module["info"] & {
  /** What comes after /docs/, with a slash at the end. */
  path: string;
  /** The Markdown file, from the root of the repository. */
  file: string;
  Content: MDXContent;
};

const FOLDER = "../../../docs/content/";
const modules = import.meta.glob<Module>("../../../docs/content/**/*.md", { eager: true });

function load(name: string): Page {
  const module = modules[`${FOLDER}${name}.md`];
  if (module === undefined) throw new Error(`docs/content/${name}.md does not exist`);
  const path = `${name.replace(/\/index$/, "")}/`;
  return { ...module.info, path, file: `docs/content/${name}.md`, Content: module.default };
}

export const overview = { ...load("index"), path: "" };

/** Every other page, in the order people should read them. */
export const groups = [
  {
    title: "Start here",
    pages: ["getting-started", "sign-in", "several-teams", "design"].map(load),
  },
  {
    title: "Reference",
    pages: [
      "reference/cli",
      "reference/environment",
      "reference/blocked-files",
      "reference/secret-filter",
      "reference/api",
      "reference/protocol",
    ].map(load),
  },
  {
    title: "Contributing",
    pages: ["contributing/index", "contributing/design-system", "contributing/session-copies"].map(
      load,
    ),
  },
];

export const pages = groups.flatMap((group) => group.pages);

const forgotten = Object.keys(modules).length - pages.length - 1;
if (forgotten > 0) throw new Error(`${String(forgotten)} files of docs/content are in no group`);

export const linkTo = (path: string) => `${import.meta.env.BASE_URL}${path}`;
