import assert from 'node:assert/strict';
import { test } from 'node:test';
import { parseDuration, parseFeed } from './parseFeed.ts';
import { isPublicAddress, safeFetch } from './safeFetch.ts';

test('blocks private, loopback and embedded-IPv4 addresses', () => {
  for (const ip of ['127.0.0.1', '10.1.2.3', '172.20.0.1', '192.168.1.1', '169.254.169.254', '100.64.0.1',
    '::1', '::', 'fe80::1', 'fd00::1', '::ffff:127.0.0.1', '64:ff9b::7f00:1', '2002:7f00:1::', 'nope']) {
    assert.equal(isPublicAddress(ip), false, ip);
  }
  for (const ip of ['1.1.1.1', '172.32.0.1', '2606:4700:4700::1111']) assert.equal(isPublicAddress(ip), true, ip);
});

test('safeFetch refuses private targets however they are written', async () => {
  for (const url of ['http://127.0.0.1/', 'http://localhost:8787/', 'http://2130706433/', 'http://0x7f.1/',
    'http://[::1]/', 'http://[::ffff:192.168.1.1]/', 'file:///etc/passwd']) {
    await assert.rejects(safeFetch(url), /not allowed|must be http/, url);
  }
});

test('parses durations', () => {
  assert.equal(parseDuration('3661'), 3661);
  assert.equal(parseDuration('01:01:01'), 3661);
  assert.equal(parseDuration('45:30'), 2730);
  assert.equal(parseDuration('soon'), null);
});

test('parses a feed and skips items without playable audio', () => {
  const feed = parseFeed(`<rss><channel><title>Tom &amp; Co</title>
    <itunes:image href="https://e.com/a.jpg"/>
    <item><title><![CDATA[One]]></title><guid isPermaLink="false">1</guid>
      <pubDate>Tue, 01 Dec 2026 10:00:00 GMT</pubDate><itunes:duration>10:00</itunes:duration>
      <enclosure url="https://e.com/1.mp3?a=1&amp;b=2" type="audio/mpeg"/></item>
    <item><title>No audio</title></item>
    <item><title>Bad</title><enclosure url="javascript:alert(1)"/></item>
  </channel></rss>`, 'https://e.com/feed');
  assert.equal(feed.title, 'Tom & Co');
  assert.equal(feed.artworkUrl, 'https://e.com/a.jpg');
  assert.deepEqual(feed.episodes, [{
    id: '1', title: 'One', audioUrl: 'https://e.com/1.mp3?a=1&b=2',
    publishedAt: '2026-12-01T10:00:00.000Z', durationSeconds: 600,
  }]);
});

test('rejects non-RSS documents', () => {
  assert.throws(() => parseFeed('<html></html>', 'https://e.com'), /not a valid RSS feed/);
});
