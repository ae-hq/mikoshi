import { Button, Icon } from "@mikoshi/ui";

import { useTheme } from "./useTheme";

/** Changes between the light and the dark mode. */
export function ThemeButton() {
  const { theme, toggle } = useTheme();

  return (
    <Button variant="secondary" size="sm" onClick={toggle}>
      <Icon name={theme === "light" ? "moon" : "sun"} size="sm" />
      {theme === "light" ? "Dark mode" : "Light mode"}
    </Button>
  );
}
