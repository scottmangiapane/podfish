import { coverSource } from "@/covers/coverSource";

test("asks for a new address when the cover changes, without saying what the original's is", () => {
  const before = coverSource("/subscriptions/1/cover", "https://example.com/secret.jpg", "large");
  const after = coverSource("/subscriptions/1/cover", "https://example.com/secret.jpg#1", "large");
  expect(before.uri).toMatch(/\/subscriptions\/1\/cover\?v=\w+&size=large$/);
  expect(before.uri).not.toContain("secret");
  expect(after.uri).not.toBe(before.uri);
  expect(coverSource("/subscriptions/1/cover", "https://example.com/secret.jpg", "large")).toEqual(before);
});
