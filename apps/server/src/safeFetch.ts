import dns from 'node:dns';
import http from 'node:http';
import https from 'node:https';
import net from 'node:net';

// Feed URLs come from users, so a request must never reach the server's own network (SSRF).
const blocked = new net.BlockList();
for (const [address, prefix] of [
  ['0.0.0.0', 8], ['10.0.0.0', 8], ['100.64.0.0', 10], ['127.0.0.0', 8], ['169.254.0.0', 16],
  ['172.16.0.0', 12], ['192.0.0.0', 24], ['192.0.2.0', 24], ['192.88.99.0', 24],
  ['192.168.0.0', 16], ['198.18.0.0', 15], ['198.51.100.0', 24], ['203.0.113.0', 24],
  ['224.0.0.0', 4], ['240.0.0.0', 4],
] as const) blocked.addSubnet(address, prefix, 'ipv4');

// Only 2000::/3 is public IPv6. These ranges inside it are not, or can embed an IPv4 address.
const publicV6 = new net.BlockList();
publicV6.addSubnet('2000::', 3, 'ipv6');
const blockedV6 = new net.BlockList();
for (const [address, prefix] of [['2001::', 23], ['2001:db8::', 32], ['2002::', 16], ['3fff::', 20]] as const) {
  blockedV6.addSubnet(address, prefix, 'ipv6');
}

export function isPublicAddress(address: string): boolean {
  switch (net.isIP(address)) {
    case 4: return !blocked.check(address, 'ipv4');
    case 6: return publicV6.check(address, 'ipv6') && !blockedV6.check(address, 'ipv6');
    default: return false;
  }
}

export class FetchError extends Error {}

// Checking inside `lookup` validates the exact address the socket connects to,
// so a hostname cannot pass the check and then re-resolve somewhere private.
const publicLookup: net.LookupFunction = (hostname, options, callback) => {
  dns.lookup(hostname, { ...options, all: true }, (error, addresses) => {
    if (error) return callback(error, '', 0);
    if (addresses.length === 0 || !addresses.every((a) => isPublicAddress(a.address))) {
      return callback(new FetchError('That address is not allowed'), '', 0);
    }
    if (options.all) return callback(null, addresses);
    callback(null, addresses[0]!.address, addresses[0]!.family);
  });
};

const MAX_BYTES = 30 * 1024 * 1024;
const MAX_REDIRECTS = 5;
const TIMEOUT_MS = 20_000;

export async function safeFetch(input: string): Promise<Buffer> {
  const signal = AbortSignal.timeout(TIMEOUT_MS);
  let url = parse(input);
  for (let i = 0; i <= MAX_REDIRECTS; i++) {
    const result = await request(url, signal);
    if (Buffer.isBuffer(result)) return result;
    url = parse(result.location, url);
  }
  throw new FetchError('Too many redirects');
}

function parse(input: string, base?: URL): URL {
  if (!URL.canParse(input, base)) throw new FetchError('Invalid URL');
  const url = new URL(input, base);
  if (url.protocol !== 'http:' && url.protocol !== 'https:') throw new FetchError('URL must be http or https');
  // Sockets skip `lookup` for literal IPs, so check those here.
  const host = url.hostname.replace(/^\[|\]$/g, '');
  if (net.isIP(host) && !isPublicAddress(host)) throw new FetchError('That address is not allowed');
  return url;
}

function request(url: URL, signal: AbortSignal): Promise<Buffer | { location: string }> {
  return new Promise((resolve, reject) => {
    const client = url.protocol === 'https:' ? https : http;
    const req = client.get(url, {
      agent: false,
      lookup: publicLookup,
      signal,
      headers: { 'user-agent': 'PodcastApp/0.1', accept: 'application/rss+xml, application/xml, text/xml, */*' },
    }, (res) => {
      const status = res.statusCode ?? 0;
      if (status >= 300 && status < 400 && res.headers.location) {
        res.destroy();
        return resolve({ location: res.headers.location });
      }
      if (status !== 200) {
        res.destroy();
        return reject(new FetchError(`Feed responded with HTTP ${status}`));
      }
      const chunks: Buffer[] = [];
      let size = 0;
      res.on('data', (chunk: Buffer) => {
        size += chunk.length;
        if (size > MAX_BYTES) res.destroy(new FetchError('Feed is too large'));
        else chunks.push(chunk);
      });
      res.on('end', () => resolve(Buffer.concat(chunks)));
      res.on('error', reject);
    });
    req.on('error', reject);
  });
}
