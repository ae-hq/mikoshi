import starlight from "@astrojs/starlight";
import tailwindcss from "@tailwindcss/vite";
import { defineConfig } from "astro/config";

import { base, branch, repository, site } from "./site.mjs";

export default defineConfig({
  site,
  base,
  trailingSlash: "always",
  telemetry: false,
  vite: { plugins: [tailwindcss()] },
  integrations: [
    starlight({
      title: "Mikoshi",
      social: [{ icon: "github", label: "GitHub", href: repository }],
      editLink: { baseUrl: `${repository}/edit/develop/docs/` },
      customCss: ["./src/styles/theme.css"],
      components: { Footer: "./src/components/Footer.astro" },
      head: [{ tag: "meta", attrs: { name: "mikoshi-branch", content: branch } }],
      sidebar: [
        { label: "Overview", link: "/" },
        { label: "Run from source", slug: "getting-started" },
        { label: "Planned design", slug: "design" },
        { label: "Design system", slug: "design-system" },
        { label: "Reference", items: [{ autogenerate: { directory: "reference" } }] },
        { label: "For maintainers", items: [{ autogenerate: { directory: "maintainers" } }] },
      ],
    }),
  ],
});
