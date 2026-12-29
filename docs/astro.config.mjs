import starlight from "@astrojs/starlight";
import tailwindcss from "@tailwindcss/vite";
import { defineConfig } from "astro/config";

import { base, repository } from "./site.mjs";

export default defineConfig({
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
      sidebar: [
        { label: "Overview", link: "/" },
        { label: "Run from source", slug: "getting-started" },
        { label: "Planned design", slug: "design" },
        { label: "Reference", items: [{ autogenerate: { directory: "reference" } }] },
        {
          label: "Contributing",
          items: [
            { label: "Contributing guide", slug: "contributing" },
            { label: "Design system", slug: "contributing/design-system" },
            { label: "Session copies", slug: "contributing/session-copies" },
          ],
        },
      ],
    }),
  ],
});
