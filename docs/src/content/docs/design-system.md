---
title: Design system
description: How Mikoshi looks, and where to change it.
---

The design system lives in `packages/ui`, and the web app and these docs both
use it. Run `make storybook` to browse it, and open **Overview** to see the
components together.

## Principles

- **Paper, ink and one green.** Surfaces are paper, text and buttons are ink. The
  brand green comes as a large flat area, never as a gradient or as body text.
- **Heavy titles, plain text.** Titles use Parkinsans at its heaviest, set tight.
  Everything else uses Special Gothic.
- **Drawn lines, no shadows.** Fields and outlined cards have a 2 px ink line,
  close to the line of the characters. Depth comes from the drawing.
- **Large radii.** Controls use 12 px, cards 24 px and large panels 40 px. Only
  badges and code are tighter, at 8 px.
- **Words can fall apart.** The home page is laid out like the folded card of a
  cassette: a name on the spine, and the same word scattered next to it.

## Agents

Each agent is a small character with a speech bubble for a head, and its logo on
it.

- `AgentFigure` draws one, standing or running. `LoadingState` uses it.
- `AgentCrowd` wraps a page and fills it with agents that run after the pointer.
  Give `data-obstacle` to the text and buttons inside, and they go around them.
  Give `data-quiet` to an area they may cover for a moment, but not stay on.

They are decorative, so screen readers skip them, and they stand still for people
who ask their system for less motion. A logo here says which tool a character
stands for. It does not mean that Mikoshi supports that tool, or that its owner
endorses Mikoshi.

## Change the brand

Every raw value is in `packages/ui/src/tokens.css`. To rebrand Mikoshi, edit the
three `--color-brand` lines at the top of that file. A token can hold a light
value, then a dark one:

```css
--color-brand-text: light-dark(oklch(0.45 0.1 113), oklch(0.82 0.16 113));
```

`make test-web` then checks that text stays readable in both modes.

## Light and dark mode

Mikoshi follows the system. To force one mode, set `data-theme="light"` or
`data-theme="dark"` on any element.
