<!--
The title becomes the commit message. Use Conventional Commits, for example:
fix(web): show an error when the server is down
-->

## What and why

<!-- What changes, and why. Link the issue: Closes #123 -->

## How it was tested

<!-- Commands you ran, what you checked by hand. Add screenshots in light and dark mode for the UI. -->

## Docs

<!--
A change that users can see must update docs/. If it does not need to, ask for the
docs-not-needed label and complete the line below with the reason.
-->

Docs not needed because:

## Checklist

- [ ] `make check` passes
- [ ] The pull request does one thing
- [ ] Generated files were not edited by hand

For front-end changes, the rules that only a reviewer can check:

- [ ] No existing component of `packages/ui` already does this
- [ ] Generic components are in `packages/ui`, feature components stay in their feature
- [ ] Names say what the component does
- [ ] Logic is in hooks, and display components only receive props
- [ ] Every new abstraction has at least two real uses
- [ ] It works with a keyboard, and contrast is good in light and dark mode
