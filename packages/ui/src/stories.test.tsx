import { composeStories, type Meta, type StoryFn } from "@storybook/react-vite";
import { cleanup, render } from "@testing-library/react";
import axe from "axe-core";
import { afterEach, describe, expect, test } from "vitest";

type StoryModule = { default: Meta } & Record<string, StoryFn | Meta>;

const modules = import.meta.glob<StoryModule>("./components/**/*.stories.tsx", { eager: true });

afterEach(cleanup);

// Color contrast needs a real browser. Check it in Storybook, in both themes.
const axeOptions = { rules: { "color-contrast": { enabled: false }, region: { enabled: false } } };

describe.each(Object.entries(modules))("%s", (_path, module) => {
  test.each(Object.entries(composeStories(module)))("%s is accessible", async (_name, Story) => {
    render(<Story />);
    const { violations } = await axe.run(document.body, axeOptions);
    expect(violations).toEqual([]);
  });
});
