import "expo-sqlite/localStorage/install";

export function read<T>(name: string, fallback: T): T {
  try {
    const value = globalThis.localStorage.getItem(name);
    return value === null ? fallback : (JSON.parse(value) as T);
  } catch {
    return fallback;
  }
}

export function write(name: string, value: unknown) {
  globalThis.localStorage.setItem(name, JSON.stringify(value));
}

export function remove(name: string) {
  globalThis.localStorage.removeItem(name);
}
