import { refreshUser } from "@/api/auth";
import type { TUser } from "@/api/types";
import { session } from "@/session";
import { resetDevice, server } from "@/testing/app";

const user = (id: string, isTrusted = false) => ({ is_trusted: isTrusted, user_id: id, username: id }) as TUser;

beforeEach(() => {
  resetDevice();
  session.start(user("a"), "token");
  server.replies["/users/me"] = () => user("a", true);
});

test("notices when the user has become trusted", async () => {
  await refreshUser();
  expect(session.get().user?.is_trusted).toBe(true);
});

test("a late reply doesn't sign someone back in", async () => {
  const refreshing = refreshUser();
  session.clear();
  await refreshing;
  expect(session.get().user).toBeNull();
});

test("a late reply doesn't replace someone else", async () => {
  const refreshing = refreshUser();
  session.start(user("b"), "other token");
  await refreshing;
  expect(session.get().user?.user_id).toBe("b");
});
