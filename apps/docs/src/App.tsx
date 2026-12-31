import { Layout } from "./components/Layout";
import { MarkdownPage } from "./pages/MarkdownPage";
import { NotFoundPage } from "./pages/NotFoundPage";
import { OverviewPage } from "./pages/OverviewPage";
import { pages } from "./content";

type AppProps = {
  /** What comes after /docs/ in the address. */
  path: string;
};

export function App({ path }: AppProps) {
  const page = pages.find((candidate) => candidate.path === path);

  return (
    <Layout path={path}>
      {path === "" && <OverviewPage />}
      {page !== undefined && <MarkdownPage page={page} />}
      {path !== "" && page === undefined && <NotFoundPage />}
    </Layout>
  );
}
