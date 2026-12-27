import "../src/styles.css";

import type { Preview } from "@storybook/react-vite";

const preview: Preview = {
  tags: ["autodocs"],
  parameters: { a11y: { test: "error" } },
  globalTypes: {
    theme: {
      toolbar: { title: "Theme", icon: "mirror", items: ["system", "light", "dark"] },
    },
  },
  initialGlobals: { theme: "system" },
  decorators: [
    (Story, { globals }) => {
      document.documentElement.dataset.theme = String(globals.theme);
      return <Story />;
    },
  ],
};

export default preview;
