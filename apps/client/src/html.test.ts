import { parseHTML, plainText } from "@/html";

function text(html: string) {
  return parseHTML(html).map(({ bullet, spans }) => [bullet, spans.map((span) => span.text).join("")].filter(Boolean).join(" "));
}

test("splits paragraphs, headings, and lists", () => {
  const html = "<h2>Links</h2><p>One &amp; two</p><ol><li>First</li><li>Second<ul><li>Nested</li></ul></li></ol>";
  expect(text(html)).toEqual(["Links", "One & two", "1. First", "2. Second", "• Nested"]);
  expect(parseHTML(html)[0].heading).toBe(true);
  expect(parseHTML(html)[4].depth).toBe(1);
});

test("keeps bold and italic text", () => {
  expect(parseHTML("<p>a <b>b <i>c</i></b></p>")[0].spans).toMatchObject([
    { bold: false, text: "a " },
    { bold: true, italic: false, text: "b " },
    { bold: true, italic: true, text: "c" },
  ]);
});

test("only links to safe addresses", () => {
  const [safe] = parseHTML('<p><a href="https://example.com/?a=1&amp;b=2">x</a></p>')[0].spans;
  const [unsafe] = parseHTML('<p><a href="javascript:alert(1)">x</a></p>')[0].spans;
  expect(safe.href).toBe("https://example.com/?a=1&b=2");
  expect(unsafe).toMatchObject({ href: undefined, text: "x" });
});

test("finds addresses in plain text without the punctuation after them", () => {
  const { spans } = parseHTML("See https://example.com/a. Bye")[0];
  expect(spans).toMatchObject([{ text: "See " }, { href: "https://example.com/a" }, { text: ". Bye" }]);
});

test("copes with broken HTML", () => {
  expect(text("a < b")).toEqual(["a < b"]);
  expect(text("</b></ul><p>still <b>here")).toEqual(["still here"]);
  expect(parseHTML("<p> </p>")).toEqual([]);
});

test("plain text keeps the line breaks", () => {
  expect(plainText("<p>One</p><ul><li>Two</li></ul>")).toBe("One\n• Two");
});
