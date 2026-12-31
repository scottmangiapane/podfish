// Updates the podcasts that Discover shows as popular. Run it from the top folder every few months,
// then look over the changes before committing them:
//
//     node --env-file=.env scripts/update-popular.mjs
//
// Apple's charts decide what's popular, but only this script ever contacts Apple. The list is made of
// Podcast Index's IDs, which the server uses to look up everything else, so it stays right if a feed moves.

import { createHash } from "node:crypto";
import { readFile, writeFile } from "node:fs/promises";

const FILE = new URL("../apps/api/directory/popular.json", import.meta.url);
const MAX_AGE_DAYS = 120; // Without a new episode.
const MIN_PODCASTS = 20; // Fewer means that something went wrong.
const PER_CATEGORY = 40;

// Apple's numbers for them. The names have to match the ones in apps/client/src/podcasts/discover.ts.
const CATEGORIES = {
  "All": null,
  "Arts": 1301,
  "Business": 1321,
  "Comedy": 1303,
  "Education": 1304,
  "Fiction": 1483,
  "Health": 1512,
  "History": 1487,
  "Kids & family": 1305,
  "Leisure": 1502,
  "Music": 1310,
  "News": 1489,
  "Religion": 1314,
  "Science": 1533,
  "Society": 1324,
  "Sports": 1545,
  "Technology": 1318,
  "True crime": 1488,
  "TV & film": 1309,
};

const { PODCAST_INDEX_KEY: key, PODCAST_INDEX_SECRET: secret } = process.env;
if (!key || !secret) throw new Error("Set PODCAST_INDEX_KEY and PODCAST_INDEX_SECRET in .env first");

const found = new Map(); // By Apple's ID, since most podcasts are in more than one chart.

async function getJSON(url, headers) {
  const response = await fetch(url, { headers: { "User-Agent": "Podfish", ...headers }, signal: AbortSignal.timeout(30_000) });
  if (!response.ok) throw new Error(`${new URL(url).host} responded with HTTP ${response.status}`);
  return response.json();
}

async function getChart(genre) {
  const filter = genre ? `/genre=${genre}` : "";
  const { feed } = await getJSON(`https://itunes.apple.com/us/rss/toppodcasts/limit=100${filter}/json`);
  return feed.entry.map((entry) => entry.id.attributes["im:id"]);
}

async function findPodcast(appleId) {
  const now = String(Math.floor(Date.now() / 1000));
  const { feed } = await getJSON(`https://api.podcastindex.org/api/1.0/podcasts/byitunesid?id=${appleId}`, {
    "Authorization": createHash("sha1").update(key + secret + now).digest("hex"),
    "X-Auth-Date": now,
    "X-Auth-Key": key,
  });
  return feed?.podcastGuid ? feed : null; // It's an empty list when there's no such podcast.
}

function isGood(podcast) {
  if (!podcast || podcast.dead || !/^en\b/i.test(podcast.language)) return false;
  const newest = podcast.newestItemPubdate ?? podcast.lastUpdateTime;
  return Date.now() / 1000 - newest < MAX_AGE_DAYS * 24 * 60 * 60;
}

async function choosePodcasts(genre) {
  const chart = await getChart(genre);
  const chosen = new Map();
  for (let i = 0; i < chart.length && chosen.size < PER_CATEGORY; i += 5) {
    const ids = chart.slice(i, i + 5);
    await Promise.all(ids.map(async (id) => found.has(id) || found.set(id, await findPodcast(id))));
    for (const podcast of ids.map((id) => found.get(id)).filter(isGood)) {
      chosen.set(podcast.podcastGuid, { guid: podcast.podcastGuid, title: podcast.title.trim() });
    }
  }
  return [...chosen.values()].slice(0, PER_CATEGORY);
}

const before = JSON.parse(await readFile(FILE, "utf8").catch(() => "{}"));
const popular = {};
for (const [name, genre] of Object.entries(CATEGORIES)) {
  popular[name] = await choosePodcasts(genre);
  if (popular[name].length < MIN_PODCASTS) throw new Error(`Only found ${popular[name].length} for ${name}, so nothing was saved`);
  const known = new Set(before[name]?.map(({ guid }) => guid));
  console.log(`${name}: ${popular[name].length}, ${popular[name].filter(({ guid }) => !known.has(guid)).length} new`);
}
await writeFile(FILE, JSON.stringify(popular, null, 2) + "\n");
