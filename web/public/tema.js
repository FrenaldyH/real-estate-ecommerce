// Chooses light or dark before the first paint, so the page never flashes white.
// It is a separate file because the Content-Security-Policy forbids scripts inside the HTML.
document.documentElement.dataset.theme =
  localStorage.getItem('rumahku-tema') ?? (matchMedia('(prefers-color-scheme: dark)').matches ? 'gelap' : 'terang')
