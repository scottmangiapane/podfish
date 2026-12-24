import { XMLParser } from 'fast-xml-parser';
import type { Episode, Feed } from './types.ts';

const parser = new XMLParser({
  ignoreAttributes: false,
  attributeNamePrefix: '@',
  parseTagValue: false,
  htmlEntities: true,
  processEntities: { enabled: true, maxTotalExpansions: 1_000_000, maxExpandedLength: 50_000_000 },
  isArray: (name) => name === 'item',
});

type Node = Record<string, unknown>;

export class ParseError extends Error {}

export function parseFeed(xml: string, url: string): Feed {
  let channel: Node | undefined;
  try {
    channel = parser.parse(xml)?.rss?.channel;
  } catch {
    throw new ParseError('That URL is not a valid RSS feed');
  }
  if (!channel || typeof channel !== 'object') throw new ParseError('That URL is not a valid RSS feed');

  const items = (channel.item ?? []) as Node[];
  return {
    url,
    title: text(channel.title) ?? url,
    author: text(channel['itunes:author']),
    artworkUrl: httpUrl(attribute(channel['itunes:image'], 'href') ?? text((first(channel.image) as Node)?.url)),
    episodes: items.map(parseEpisode).filter((episode) => episode !== null),
  };
}

function parseEpisode(item: Node): Episode | null {
  const audioUrl = httpUrl(attribute(item.enclosure, 'url'));
  if (!audioUrl) return null;
  const published = Date.parse(text(item.pubDate) ?? '');
  return {
    id: text(item.guid) ?? audioUrl,
    title: text(item.title) ?? 'Untitled episode',
    audioUrl,
    publishedAt: Number.isNaN(published) ? null : new Date(published).toISOString(),
    durationSeconds: parseDuration(text(item['itunes:duration'])),
  };
}

// itunes:duration is either plain seconds or [HH:]MM:SS.
export function parseDuration(value: string | null): number | null {
  if (!value || !/^\d+(:\d{1,2}){0,2}(\.\d+)?$/.test(value)) return null;
  return Math.round(value.split(':').reduce((total, part) => total * 60 + Number(part), 0));
}

const first = (value: unknown): unknown => (Array.isArray(value) ? value[0] : value);

function text(value: unknown): string | null {
  const node = first(value);
  const raw = node && typeof node === 'object' ? (node as Node)['#text'] : node;
  return typeof raw === 'string' && raw.trim() ? raw.trim() : null;
}

function attribute(value: unknown, name: string): string | null {
  const node = first(value);
  return node && typeof node === 'object' ? text((node as Node)[`@${name}`]) : null;
}

function httpUrl(value: string | null): string | null {
  return value && URL.canParse(value) && /^https?:$/.test(new URL(value).protocol) ? value : null;
}
