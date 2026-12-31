import "../src/styles.css";

import type { Preview } from "@storybook/react-vite";

const preview: Preview = {
  tags: ["autodocs"],
  parameters: { a11y: { test: "error" } },
  globalTypes: {
    theme: {
      toolbar: { title: "Theme", icon: "mirror", items: ["light", "dark"] },
    },
  },
  initialGlobals: { theme: "light" },
  decorators: [
    (Story, { globals }) => {
      document.documentElement.dataset.theme = String(globals.theme);
      return <Story />;
    },
  ],
};

export default preview;
