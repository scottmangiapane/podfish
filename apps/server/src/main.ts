import http from 'node:http';
import { ParseError, parseFeed } from './parseFeed.ts';
import { FetchError, safeFetch } from './safeFetch.ts';

// Prototype only: there are no accounts yet, so listen on this machine alone.
const HOST = process.env.HOST ?? '127.0.0.1';
const PORT = Number(process.env.PORT ?? 8787);
const WEB_ORIGIN = process.env.WEB_ORIGIN ?? 'http://localhost:8081';

const server = http.createServer(async (req, res) => {
  const send = (status: number, body: unknown) => {
    res.writeHead(status, {
      'content-type': 'application/json; charset=utf-8',
      'access-control-allow-origin': WEB_ORIGIN,
    });
    res.end(JSON.stringify(body));
  };

  const { pathname, searchParams } = new URL(req.url ?? '/', 'http://server');
  if (req.method !== 'GET' || pathname !== '/feed') return send(404, { error: 'Not found' });

  const feedUrl = searchParams.get('url');
  if (!feedUrl) return send(400, { error: 'Missing url' });

  try {
    send(200, parseFeed((await safeFetch(feedUrl)).toString('utf8'), feedUrl));
  } catch (error) {
    // Feed URLs can contain private tokens, so they are never logged.
    if (error instanceof FetchError || error instanceof ParseError) return send(422, { error: error.message });
    send(502, { error: 'Could not load that feed' });
  }
});

server.listen(PORT, HOST, () => console.log(`Server listening on http://${HOST}:${PORT}`));
