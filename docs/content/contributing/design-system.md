---
title: Design system
description: How Mikoshi looks, and where to change it.
---

The design system lives in `packages/ui`, and the web app and these docs both
use it. Run `make storybook` to browse it, and open **Overview** to see the
components together.

## Principles

Mikoshi looks like the first black and white screens, with the charm of a Japanese
festival. A mikoshi is a small shrine that a team carries together.

- **Black and white, and nothing in between.** No gray, no other color. The dark mode is
  the exact reverse. What matters most is on a solid block, white on black.
- **One font, one weight.** Mikoshi Grotesk is Instrument Sans with right angles on its
  `r`, `t` and `1`. Size alone makes the hierarchy.
- **Titles in steps.** The title of a page can be very large, on black blocks that step
  to the side. A notch can cut its letters a little. Never cut anything else.
- **Small texts in the corners.** Who speaks, when, and where it comes from sit in the
  notches of a box.
- **Straight lines.** Two pixels thick, with right angles. Nothing is round, and nothing
  has a shadow.
- **Rabbits say it first.** They show what agents do, and words always say it too.
- **One main action.** A card or a dialog has two buttons at most, and only one of
  them is solid.

## States

Every control reacts the same way, whatever its shape or color. Give it the class
`interactive`, and choose only its shape and its resting colors.

| State        | What it looks like                                                 | How to set it                                         |
| ------------ | ------------------------------------------------------------------ | ----------------------------------------------------- |
| Hover        | Black and white swap, except in a field                            | The pointer                                           |
| Pressed      | The same, and a little smaller, unless it opens a menu or a dialog | The pointer or the keyboard                           |
| Focus        | A line around it, with a gap                                       | The keyboard, or a click in a field                   |
| Open         | Stays swapped                                                      | `aria-expanded`, which a menu or a dialog sets itself |
| Current page | Stays swapped                                                      | `aria-current`                                        |
| Selected     | Stays swapped                                                      | `aria-pressed`, `aria-selected` or `aria-checked`     |
| Invalid      | A line twice as thick                                              | `aria-invalid`, with a message next to the field      |
| Disabled     | A dashed line, and no fill                                         | `disabled`                                            |
| Loading      | The label gives way to an icon that turns                          | `loading` and `loadingLabel` on `Button`              |

States come from the attributes that screen
readers use, so what people see and what they hear never differ.

`packages/ui/src/states.css` says what each state does, and the `--state-` tokens
say how strong it is. Change one there, and every control follows, in these docs
too. The **States** and **Menu States** stories show every control in every state, in both modes.

## Which component to use

| To                                                | Use             | Good to know                                                                                                     |
| ------------------------------------------------- | --------------- | ---------------------------------------------------------------------------------------------------------------- |
| Ask for a text                                    | `Field`         | It links the label, the help and the error to its `Input`. `Input` alone is for a field without a visible label. |
| Offer several actions behind one button           | `Menu`          | Put a `MenuItem` for each action. For one or two actions, show the buttons instead.                              |
| Change one setting among a few                    | `Menu`          | Put a `MenuChoice` for each choice, inside `MenuChoices`.                                                        |
| Say something about a part of the page            | `Alert`         | Keep it on the page when its state changes, so that screen readers announce it.                                  |
| Say that a whole page is empty, loading or failed | `EmptyState`    | Or `LoadingState` and `ErrorState`.                                                                              |
| Show who did something                            | `Avatar`        | Always write the name next to it, because screen readers skip it. Without a picture, it has initials.            |
| Give a command or a link to copy                  | `CopyBlock`     | It says when the browser refuses.                                                                                |
| Ask before an action that cannot be undone        | `ConfirmDialog` | It stays open until the action ends. When it fails, people can try again.                                        |
| Ask or explain anything else above the page       | `Dialog`        |                                                                                                                  |
| Write the large title of a page                   | `TitleBlock`    | Cut the title in two or three short lines. The last one is the shortest when something sits next to it.          |
| Show a message or a scene with its source         | `NotchBox`      | Each corner can hold a short text.                                                                               |
| Put two actions side by side                      | `ButtonRow`     | They share the line between them.                                                                                |
| Show a state or a short label                     | `Badge`         | `mark` adds a square, full for on and empty for off.                                                             |
| Show several things of the same kind              | `List`          | Each `ListItem` has a title, and can have details, a picture and actions.                                        |

Names can be long and come from people. `Field`, `Menu`, `Alert`, `CopyBlock`,
`ConfirmDialog` and `List` wrap them. Buttons and badges keep their text on one line, so
give a button a maximum width, and put the name inside an element with `truncate`.

When a confirmed action removes its own button, such as the one of a row, tell
`ConfirmDialog` where the focus goes with `focusAfterRemoval`.

## Movement

Everything is short. Colors swap at once, and a button shrinks in 120 ms. What floats
appears and goes in 100 ms. Characters move in steps, like the drawings of an old game.
The values are the `--animate-`, `--frame-` and `--default-transition-` tokens. For people
who ask their system for less motion, nothing moves or grows.

## Icons, lines and layers

- **Icons** come from [Lucide](https://lucide.dev), through `Icon`. To add one, give
  it a name in `packages/ui/src/components/Icon/icons.ts`. An icon always sits next
  to words, because screen readers skip it.
- **Lines** use `border-line border-foreground`.
- **Solid blocks** use `solid`. It swaps black and white for everything inside, so a link
  or a button in it needs nothing more. Never set a color for that yourself. One solid block can
  hold another, but not two levels of them.
- **Layers** are ordered in the tokens: `z-raised`, `z-decoration`, `z-dialog`, then `z-menu`.

`make check` refuses a component that writes its own hover, line width, layer or
shadow, and a control that is missing from the **States** story.

## Agents

Each agent is a pixel rabbit in the coat of a festival.

- **Its color says whose it is.** Your agent is black, and the ones of others are white,
  in both modes. That is the `owner` prop, `mine` or `theirs`.
- **Its eyes and its crest say which tool it is.** Claude Code has a ring around a cross,
  Codex has three bars, and Gemini has twin diamonds. We drew these crests. They are not
  the logos of the companies, whose rules do not let others redraw them, so always write
  the name of the tool too. A crest does not mean that Mikoshi supports that tool, or
  that its owner endorses Mikoshi.
- **Its ears say what it does.** That is the `mood` prop: `ready`, `listening`,
  `answered`, `waiting`, `asleep` or `failed`.

People are not rabbits: they have hair and a plain shirt.

| Component         | What it shows                                                                                           |
| ----------------- | ------------------------------------------------------------------------------------------------------- |
| `AgentFigure`     | One agent, from head to feet. It can stand, run, wave, cheer, sit or hold a sheet.                      |
| `AgentHead`       | Only the head, for a small place. `Alert`, `ErrorState` and `Field` use it.                             |
| `AgentCrowd`      | Agents that come toward the pointer, below the text of a page. They go around what has `data-obstacle`. |
| `AgentRelay`      | A person who runs between two agents with sheets of paper, or agents who send them to each other.       |
| `AgentProcession` | Two agents who carry a small shrine.                                                                    |

They are all decorative, so screen readers skip them. They stand still for people who ask
their system for less motion.

The drawings are in `packages/ui/src/figure`, as rows of cells. To add an agent, give it
eyes and a crest in `agents.ts`. Show them at a multiple of their grid, or their pixels
blur.

## Change the brand

Every raw value is in `packages/ui/src/tokens.css`. The colors come from two lines at the
top of that file, `--color-black` and `--color-white`. The tests keep them pure black and
pure white, so change `packages/ui/src/tokens.test.ts` too.

The font is `packages/ui/src/fonts/mikoshi-grotesk.woff2`, and `tools/font/build.py` says
how to build it again. The small icon of the browser tab is `packages/site/src/favicon.svg`.

## Light and dark mode

Everything is light by default. In the web app and these docs, a button at the bottom
of the page turns the dark mode on, and the browser keeps the choice. To choose the
mode of one part of a page, set `data-theme="light"` or `data-theme="dark"` on any
element.
