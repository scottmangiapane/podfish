// Runs before the page shows up, so that it doesn't flash white. The app takes over from there.
(() => {
  const appearance = localStorage.getItem("appearance"); // As saved by src/theme.ts.
  if (appearance === '"dark"') document.documentElement.style.colorScheme = "dark";
  if (appearance === '"light"') document.documentElement.style.colorScheme = "light";
})();
