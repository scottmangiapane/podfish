import { toOPML } from "@/podcasts/opml";

test("exported podcasts are escaped", () => {
  const file = toOPML([{ rss: "https://example.com/feed?a=1&b=2", title: 'Q&A: "1 < 2"\u0007' }]);
  expect(file).toContain('title="Q&amp;A: &quot;1 &lt; 2&quot; "');
  expect(file).toContain('xmlUrl="https://example.com/feed?a=1&amp;b=2"');
});

test("podcasts without a title use their address", () => {
  expect(toOPML([{ rss: "https://example.com/feed", title: "" }])).toContain('text="https://example.com/feed"');
  expect(toOPML([{ rss: "", title: "No address" }])).not.toContain("<outline");
});
