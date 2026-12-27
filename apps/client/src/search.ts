import { createStore } from "@/store";

// Shared because the search box is in the sidebar on wide screens, and on the page otherwise.
const store = createStore({ text: "" });

export const search = {
  use: store.use,
  setText: (text: string) => store.set({ text }),
};
