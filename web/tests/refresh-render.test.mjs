import test from "node:test";
import assert from "node:assert/strict";
import { build } from "esbuild";

// Render the actual Workers page with synthetic query states. This catches a
// background error replacing the table, including when the last list is empty.
const result = await build({
  stdin: {
    contents: `import React from "react"; import { renderToStaticMarkup } from "react-dom/server"; import WorkersPage from "./src/pages/WorkersPage.tsx"; export const render = () => renderToStaticMarkup(React.createElement(WorkersPage));`,
    resolveDir: new URL("..", import.meta.url).pathname,
    loader: "tsx",
  },
  bundle: true, write: false, platform: "node", format: "esm", jsx: "automatic",
  banner: { js: `import { createRequire } from "node:module"; const require = createRequire(process.cwd() + "/package.json");` },
  plugins: [{
    name: "synthetic-page-dependencies",
    setup(build) {
      build.onResolve({ filter: /^(lucide-react|react-router-dom|@\/)/ }, args => ({ path: args.path, namespace: "stub" }));
      build.onLoad({ filter: /.*/, namespace: "stub" }, args => {
        if (args.path.endsWith("/queues/hooks")) return { contents: "export const useWorkers = () => globalThis.__workersQuery;" };
        if (args.path.endsWith("/useClientPagination")) return { contents: "export const useClientPagination = rows => ({ pageItems: rows, resetPage() {}, setPage() {}, setPageSize() {} });" };
        if (args.path.endsWith("/useDocumentTitle")) return { contents: "export const useDocumentTitle = () => {};" };
        const names = {
          "lucide-react": "Cpu RefreshCw", "react-router-dom": "Link",
          ErrorCard: "ErrorCard", RelativeTime: "RelativeTime", button: "Button", card: "Card",
          DataPagination: "DataPagination", EmptyState: "EmptyState", FilterToolbar: "FilterToolbar",
          PageContainer: "PageContainer", PageHeader: "PageHeader", TableSkeleton: "TableSkeleton",
          table: "Table TableBody TableCell TableHead TableHeader TableRow",
        };
        const key = args.path.split("/").pop();
        const exports = names[args.path] ?? names[key];
        assert.ok(exports, `unexpected import ${args.path}`);
        return { resolveDir: new URL("..", import.meta.url).pathname, contents: `import React from "react"; ${exports.split(" ").map(name => `export const ${name} = p => React.createElement("div", null, p.title, p.children);`).join("\n")}` };
      });
    },
  }],
});
const { render } = await import(`data:text/javascript;base64,${Buffer.from(result.outputFiles[0].text).toString("base64")}`);
const query = overrides => ({ data: undefined, isError: false, isLoading: false, isFetching: false, dataUpdatedAt: 0, refetch() {}, ...overrides });

test("workers retain cached rows and show a retry notice after refresh fails", () => {
  globalThis.__workersQuery = query({ data: [{ worker: "synthetic-worker", queue: "example", workflow_tasks: 1, activity_tasks: 0 }] });
  assert.match(render(), /synthetic-worker/);
  globalThis.__workersQuery = query({ ...globalThis.__workersQuery, isError: true, error: new Error("offline") });
  const stale = render();
  assert.match(stale, /synthetic-worker/);
  assert.match(stale, /Refresh failed\. Showing the last results\./);
  assert.doesNotMatch(stale, /Workers couldn’t be loaded/);
  globalThis.__workersQuery = query({ data: [], isError: true, error: new Error("offline") });
  assert.match(render(), /Refresh failed\. Showing the last results\./);
});

test("workers show the full error on a first-load failure", () => {
  globalThis.__workersQuery = query({ isError: true, error: new Error("offline") });
  const html = render();
  assert.match(html, /Workers couldn’t be loaded/);
  assert.doesNotMatch(html, /Showing the last results/);
});
