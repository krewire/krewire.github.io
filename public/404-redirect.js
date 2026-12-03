// Static-host 404 fallback: resolve clean URLs to their sibling .html file.
// Served verbatim from public/ so it never enters the site-wide asset bundle.
(function () {
  var path = window.location.pathname;
  var search = window.location.search;
  var hash = window.location.hash;
  if (path.endsWith('.html')) return;
  if (path.endsWith('/')) {
    var withoutSlash = path.slice(0, -1);
    window.location.href = withoutSlash + '.html' + search + hash;
    return;
  }
  window.location.href = path + '.html' + search + hash;
})();
