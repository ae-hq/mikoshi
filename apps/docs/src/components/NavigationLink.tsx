import { linkTo } from "../content";

type NavigationLinkProps = {
  path: string;
  isCurrent: boolean;
  children: string;
};

export function NavigationLink({ path, isCurrent, children }: NavigationLinkProps) {
  return (
    <a
      href={linkTo(path)}
      aria-current={isCurrent ? "page" : undefined}
      className="interactive border-line border-transparent px-3 py-1"
    >
      {children}
    </a>
  );
}
