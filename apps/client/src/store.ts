import { useSyncExternalStore } from "react";

/** State that lives outside React, so it also works when no screen is open. */
export function createStore<T extends object>(initial: T) {
  let state = initial;
  const listeners = new Set<() => void>();

  function get() {
    return state;
  }

  function set(patch: Partial<T>) {
    state = { ...state, ...patch };
    listeners.forEach((listener) => listener());
  }

  function subscribe(listener: () => void) {
    listeners.add(listener);
    return () => void listeners.delete(listener);
  }

  /** The selector must return a primitive or part of the state, not a new object. */
  function use<S>(selector: (state: T) => S): S {
    return useSyncExternalStore(subscribe, () => selector(state), () => selector(state));
  }

  return { get, set, subscribe, use };
}
