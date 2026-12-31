import { Badge } from "@mikoshi/ui";

export function TopBar() {
  return (
    <header data-obstacle="" className="flex items-center justify-between p-4 sm:px-6">
      <p className="text-base font-semibold">Mikoshi</p>
      <Badge variant="brand">Early development</Badge>
    </header>
  );
}
