export interface TSpan {
  bold: boolean;
  href?: string;
  italic: boolean;
  text: string;
}

export interface TBlock {
  bullet?: string;
  depth: number; // of nested lists
  heading: boolean;
  spans: TSpan[];
}

const BLOCK_TAGS = /^(blockquote|div|h[1-6]|li|ol|p|ul)$/;
const ENTITIES: Record<string, string> = { amp: "&", gt: ">", lt: "<", nbsp: " ", quot: '"' };
const SAFE_LINK = /^(https?:\/\/|mailto:)/i;
const TOKENS = /<(\/?)([a-z][a-z0-9]*)([^>]*)>|[^<]+|</gi;
const URLS = /(https?:\/\/[^\s<>"]*[^\s<>".,;:!?'()[\]])/i;

/** Descriptions are HTML, but only their text is shown. */
export function plainText(html: string) {
  const text = html
    .replace(/<li>/gi, "• ")
    .replace(/<br\s*\/?>|<\/(blockquote|div|h[1-6]|li|ol|p|ul)>/gi, "\n")
    .replace(/<[^>]*>/g, "");
  return decodeEntities(text).replace(/\n{3,}/g, "\n\n").trim();
}

/** Splits HTML into paragraphs, headings, and list items that native text can show. */
export function parseHTML(html: string): TBlock[] {
  const blocks: TBlock[] = [];
  const lists: { count: number; ordered: boolean }[] = [];
  const isPlain = !/<[a-z]/i.test(html); // Its line breaks are all the formatting it has.
  let bold = 0;
  let bullet: string | undefined;
  let heading = false;
  let href: string | undefined;
  let italic = 0;
  let spans: TSpan[] = [];

  function add(text: string, link = href) {
    spans.push({ bold: bold > 0, href: link, italic: italic > 0, text });
  }

  function endBlock() {
    const trimmed = trim(spans);
    spans = [];
    if (trimmed.length === 0) return;
    blocks.push({ bullet, depth: Math.max(0, lists.length - 1), heading, spans: trimmed });
    bullet = undefined;
  }

  for (const [token, slash, name, attributes] of html.matchAll(TOKENS)) {
    if (!name) {
      const text = decodeEntities(token);
      const spaced = isPlain ? text : text.replace(/\s+/g, " ");
      if (href) add(spaced);
      // Odd parts are the URLs, since the pattern has one group.
      else spaced.split(URLS).forEach((part, index) => part && add(part, index % 2 === 1 ? part : undefined));
      continue;
    }

    const tag = name.toLowerCase();
    const opening = slash === "";
    if (BLOCK_TAGS.test(tag)) endBlock();
    if (tag === "br") add("\n");
    else if (tag === "b" || tag === "strong") bold = Math.max(0, bold + (opening ? 1 : -1));
    else if (tag === "i" || tag === "em") italic = Math.max(0, italic + (opening ? 1 : -1));
    else if (tag === "a") href = opening ? getLink(attributes) : undefined;
    else if (/^h[1-6]$/.test(tag)) heading = opening;
    else if (tag === "ol" || tag === "ul") {
      if (opening) lists.push({ count: 0, ordered: tag === "ol" });
      else lists.pop();
    } else if (tag === "li") {
      const list = lists.at(-1);
      if (list && opening) list.count++;
      bullet = opening ? (list?.ordered ? `${list.count}.` : "•") : undefined;
    }
  }
  endBlock();
  return blocks;
}

function getLink(attributes: string) {
  const link = decodeEntities(/href="([^"]*)"/i.exec(attributes)?.[1] ?? "").trim();
  return SAFE_LINK.test(link) ? link : undefined;
}

/** Removes space around a block, along with spans that have nothing else. */
function trim(spans: TSpan[]) {
  const result = spans.map((span) => ({ ...span }));
  while (result.length > 0 && !(result[0].text = result[0].text.trimStart())) result.shift();
  while (result.length > 0) {
    const last = result[result.length - 1];
    last.text = last.text.trimEnd();
    if (last.text) break;
    result.pop();
  }
  return result;
}

function decodeEntities(text: string) {
  return text.replace(/&(?:#(\d{1,6})|([a-z]+));/gi, (entity, code, name) =>
    code ? String.fromCodePoint(Number(code)) : ENTITIES[name] ?? entity);
}
