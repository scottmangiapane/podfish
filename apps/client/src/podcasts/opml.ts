import type { TPodcast } from "@/api/types";
import { podcastName } from "@/podcasts/podcasts";

/** Makes a file that other podcast apps can import. */
export function toOPML(podcasts: Pick<TPodcast, "rss" | "title">[]) {
  const outlines = podcasts.filter(({ rss }) => rss).map((podcast) => {
    const name = escape(podcastName(podcast));
    return `    <outline type="rss" text="${name}" title="${name}" xmlUrl="${escape(podcast.rss)}"/>\n`;
  });
  return `<?xml version="1.0" encoding="UTF-8"?>
<opml version="2.0">
  <head>
    <title>Podcasts</title>
  </head>
  <body>
${outlines.join("")}  </body>
</opml>
`;
}

function escape(text: string) {
  return text
    .replace(/[\u0000-\u001f]+/g, " ") // Most of these aren't allowed in XML at all.
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}
