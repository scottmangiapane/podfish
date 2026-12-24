/**
 * Runs a task one at a time. Asking while it's running makes it run once more afterwards,
 * and so does returning true. The task must handle its own errors.
 */
export function oneAtATime(task: () => Promise<boolean>): () => Promise<void> {
  let again = false;
  let running: Promise<void> | null = null;

  async function loop() {
    while (again) {
      again = false;
      if (await task()) again = true;
    }
  }

  return () => {
    again = true;
    running ??= loop().finally(() => {
      running = null;
    });
    return running;
  };
}
