// Static-host 404 fallback: resolve clean URLs to their sibling .html file.
// Compiled to 404-redirect.js during `krew build`.
(function (): void {
  const path: string = window.location.pathname;
  const search: string = window.location.search;
  const hash: string = window.location.hash;
  if (path.endsWith(".html")) return;
  if (path.endsWith("/")) {
    const withoutSlash = path.slice(0, -1);
    window.location.href = withoutSlash + ".html" + search + hash;
    return;
  }
  window.location.href = path + ".html" + search + hash;
})();
