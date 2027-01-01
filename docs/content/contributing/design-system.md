---
title: Design system
description: How Mikoshi looks, and where to change it.
---

The design system lives in `packages/ui`, and the web app and these docs both
use it. Run `make storybook` to browse it, and open **Overview** to see the
components together.

## Principles

The interface stays out of the way, and the characters bring the fun.

- **Black, white and gray.** Text, icons and the main button are ink on white, or
  the reverse in dark mode.
- **Green, now and then.** One olive green in three strengths. The deep one marks
  the one thing that matters on a page, with white text on it. The soft one is a
  quiet fill, for a badge. The vivid one is for the characters, and never goes
  behind text. Links are green too: deep in light mode, vivid in dark mode.
- **The fonts of the system.** Few sizes, medium weights, no decorative font. Titles
  stand out by their size, not by their weight.
- **Quiet lines.** One pixel, in light gray. Only what floats over the page, such as
  a dialog or a menu, has a shadow.
- **Round shapes.** Buttons and badges are fully round, cards use 16 px, fields
  10 px and code 6 px.
- **One main action.** A card or a dialog has two buttons at most, and only one of
  them is filled.

They follow the [UI guidelines of OpenAI](https://developers.openai.com/plugins/concepts/ui-guidelines),
adapted to a product of its own. Movement and reactions follow
[shadcn/ui](https://ui.shadcn.com).

## States

Every control reacts the same way, whatever its shape or color. Give it the class
`interactive`, and choose only its shape and its resting colors.

| State        | What it looks like                                                    | How to set it                                         |
| ------------ | --------------------------------------------------------------------- | ----------------------------------------------------- |
| Hover        | A light wash of the color of its text, or a darker line on a field    | The pointer                                           |
| Pressed      | The same wash, and one pixel down, unless it opens a menu or a dialog | The pointer or the keyboard                           |
| Focus        | A soft ink ring that grows around it                                  | The keyboard, or a click in a field                   |
| Open         | The wash stays                                                        | `aria-expanded`, which a menu or a dialog sets itself |
| Current page | A gray fill and bolder words                                          | `aria-current`                                        |
| Selected     | A gray fill and an ink line                                           | `aria-pressed`, `aria-selected` or `aria-checked`     |
| Invalid      | A red line, much stronger than the gray one                           | `aria-invalid`, with a message next to the field      |
| Disabled     | Gray text on gray, and no line                                        | `disabled`                                            |
| Loading      | The label gives way to an icon that turns                             | `loading` and `loadingLabel` on `Button`              |

None of them relies on color alone. States come from the attributes that screen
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
| Show several things of the same kind              | `List`          | Each `ListItem` has a title, and can have details, a picture and actions.                                        |

Names can be long and come from people. `Field`, `Menu`, `Alert`, `CopyBlock`,
`ConfirmDialog` and `List` wrap them. Buttons and badges keep their text on one line, so
give a button a maximum width, and put the name inside an element with `truncate`.

When a confirmed action removes its own button, such as the one of a row, tell
`ConfirmDialog` where the focus goes with `focusAfterRemoval`.

## Movement

Everything is short. A state changes in 150 ms. What floats grows a little as it
appears, and shrinks as it goes, in 100 ms. The values are the `--animate-` and
`--default-transition-` tokens. For people who ask their system for less motion,
nothing moves or grows, and only colors change.

## Icons, lines and layers

- **Icons** come from [Lucide](https://lucide.dev), through `Icon`. To add one, give
  it a name in `packages/ui/src/components/Icon/icons.ts`. An icon always sits next
  to words, because screen readers skip it.
- **Lines** use `border-line`, with `border-border` around cards and
  `border-border-strong` around controls.
- **Layers** are ordered in the tokens: `z-decoration`, `z-dialog`, then `z-menu`. What floats
  uses `shadow-overlay`.

`make check` refuses a component that writes its own hover, line width, layer or
shadow, and a control that is missing from the **States** story.

## Agents

Each agent is a small character with an old computer for a head, and its logo on the
screen. Its arms get thinner down to the hands, its feet are pointed, and the side of
the computer is filled with the vivid green.

- `AgentFigure` draws one, standing or running. `LoadingState` uses it.
- `AgentCrowd` wraps a page and fills the room below its text with agents that lean
  toward the pointer. Each one stays near its home and keeps some room around it.
  Give `data-obstacle` to the text and buttons inside, and they go around them.
- `AgentRelay` tells a story in a loop: a person runs between two agents with sheets of
  paper, or the agents throw them to each other. An answer is on a vivid green sheet.

They are decorative, so screen readers skip them, and they stand still for people
who ask their system for less motion. A logo here says which tool a character
stands for. It does not mean that Mikoshi supports that tool, or that its owner
endorses Mikoshi.

## Change the brand

Every raw value is in `packages/ui/src/tokens.css`. To rebrand Mikoshi, edit the
five `--color-brand` lines at the top of that file. A token can hold a light
value, then a dark one:

```css
--color-brand-text: light-dark(oklch(0.507 0.122 121.2), oklch(0.778 0.146 116.3));
```

`make test-web` then checks that text stays readable in both modes.

## Light and dark mode

Everything is light by default. In the web app and these docs, a button at the bottom
of the page turns the dark mode on, and the browser keeps the choice. To choose the
mode of one part of a page, set `data-theme="light"` or `data-theme="dark"` on any
element.
