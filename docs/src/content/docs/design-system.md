---
title: Design system
description: How Mikoshi looks, and where to change it.
---

The design system lives in `packages/ui`, and the web app and these docs both
use it. Run `make storybook` to browse it, and open **Overview** to see the
components together.

## Principles

- **Ink and paper.** Text, buttons and surfaces are neutral. Grays come from
  lighter or darker layers, not from a long list of colors.
- **Two lights.** Blue and orange stand for two agents that meet. They appear in
  the `Orbs` mark, in the loader and in the glow of a `Spotlight`, and nowhere
  as decoration.
- **Round and nested.** Buttons are pills. Panels use a 32 px radius, cards 24 px
  and fields 16 px, so that a shape inside another always takes a smaller step.
- **Quiet depth.** Surfaces are held by a hairline and a wide, faint shadow.

## Change the brand

Every raw value is in `packages/ui/src/tokens.css`. To rebrand Mikoshi, edit the
four `--color-brand` lines at the top of that file. Each token holds its light
value, then its dark one:

```css
--color-brand: light-dark(oklch(0.7 0.19 42), oklch(0.7 0.19 42));
```

`make test-web` then checks that text stays readable in both modes.

## Light and dark mode

Mikoshi follows the system. To force one mode, set `data-theme="light"` or
`data-theme="dark"` on any element.
