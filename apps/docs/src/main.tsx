import "./index.css";

import { StrictMode } from "react";
import { createRoot, hydrateRoot } from "react-dom/client";

import { App } from "./App";

const root = document.querySelector("#root");
if (root === null) throw new Error("index.html has no #root element");

// The Go server adds the slash at the end of an address, but "make docs" does not.
const path = location.pathname.slice(import.meta.env.BASE_URL.length).replace(/[^/]$/, "$&/");

const app = (
  <StrictMode>
    <App path={path} />
  </StrictMode>
);

// "make docs" serves an empty page. The built ones already hold their HTML.
if (root.firstElementChild === null) createRoot(root).render(app);
else hydrateRoot(root, app);
