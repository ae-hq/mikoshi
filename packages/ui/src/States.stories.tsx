import type { Meta, StoryObj } from "@storybook/react-vite";
import type { ReactNode } from "react";

import { Button, ButtonLink, type ButtonProps, Icon, Input, TextLink } from "./index";

const meta = {
  parameters: {
    layout: "fullscreen",
    // Holds the controls of a column in a state that needs a pointer or a keyboard.
    pseudo: {
      hover: ["[data-state='hover'] *"],
      active: ["[data-state='pressed'] *"],
      focusVisible: ["[data-state='focus'] *"],
    },
  },
} satisfies Meta;

export default meta;

const states = [
  "rest",
  "hover",
  "pressed",
  "focus",
  "selected",
  "loading",
  "disabled",
  "invalid",
] as const;

type State = (typeof states)[number];

const variants = ["primary", "brand", "secondary", "soft", "ghost", "danger"] as const;

function buttonIn(state: State, variant: ButtonProps["variant"]): ReactNode {
  if (state === "invalid") return null;
  return (
    <Button
      variant={variant}
      aria-pressed={state === "selected" ? true : undefined}
      disabled={state === "disabled"}
      loading={state === "loading"}
      loadingLabel="Saving"
    >
      <Icon name="check" size="sm" />
      Save
    </Button>
  );
}

function linkIn(state: State): ReactNode {
  if (state === "invalid" || state === "loading" || state === "disabled") return null;
  return (
    <ButtonLink
      variant="ghost"
      href="https://example.com"
      aria-current={state === "selected" ? "page" : undefined}
    >
      Team
    </ButtonLink>
  );
}

function textLinkIn(state: State): ReactNode {
  if (state !== "rest" && state !== "hover" && state !== "pressed" && state !== "focus")
    return null;
  return <TextLink href="https://example.com">Team</TextLink>;
}

function inputIn(state: State): ReactNode {
  if (state === "pressed" || state === "selected" || state === "loading") return null;
  return (
    <Input
      aria-label={state}
      className="w-40"
      defaultValue="Ada"
      disabled={state === "disabled"}
      aria-invalid={state === "invalid"}
    />
  );
}

const rows: { name: string; render: (state: State) => ReactNode }[] = [
  ...variants.map((variant) => ({
    name: `Button ${variant}`,
    render: (state: State) => buttonIn(state, variant),
  })),
  { name: "ButtonLink", render: linkIn },
  { name: "TextLink", render: textLinkIn },
  { name: "Input", render: inputIn },
];

/** Every control in every state it has, in both modes. A new control adds its row here. */
export const States: StoryObj = {
  render: () => (
    <>
      {(["light", "dark"] as const).map((theme) => (
        <div key={theme} data-theme={theme} className="overflow-x-auto bg-canvas p-8">
          <table className="text-left text-sm text-foreground">
            <thead>
              <tr>
                <th scope="col" className="p-3 font-semibold">
                  {theme}
                </th>
                {states.map((state) => (
                  <th key={state} scope="col" className="p-3 font-semibold">
                    {state}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody>
              {rows.map(({ name, render }) => (
                <tr key={name}>
                  <th scope="row" className="p-3 font-normal whitespace-nowrap">
                    {name}
                  </th>
                  {states.map((state) => (
                    <td key={state} data-state={state} className="p-3">
                      {render(state)}
                    </td>
                  ))}
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      ))}
    </>
  ),
};
