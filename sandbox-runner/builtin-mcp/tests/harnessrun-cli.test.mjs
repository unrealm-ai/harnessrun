import assert from 'node:assert/strict';
import { createServer } from 'node:http';
import test from 'node:test';
import { isHarnessRunCLIPath, harnessrunCLIShellEnvironment, relayHarnessRunCLI } from '../dist/harnessrun-cli.js';

test('isHarnessRunCLIPath accepts only canonical two-segment CLI routes', () => {
  assert.equal(isHarnessRunCLIPath('/harnessrun-cli/schedule/create'), true);
  assert.equal(isHarnessRunCLIPath('/harnessrun-cli/group-history/messages'), true);
  assert.equal(isHarnessRunCLIPath('/harnessrun-cli/media/edit-image'), true);
  assert.equal(isHarnessRunCLIPath('/harnessrun-cli/..'), false);
  assert.equal(isHarnessRunCLIPath('/harnessrun-cli/schedule/create?x=1'), false);
  assert.equal(isHarnessRunCLIPath('/harnessrun-cli/a/b/c'), false);
  assert.equal(isHarnessRunCLIPath('/mcp'), false);
});

test('harnessrunCLIShellEnvironment exports port and grant', () => {
  assert.deepEqual(harnessrunCLIShellEnvironment(19001, 'payload.sig'), {
    HARNESSRUN_CLI_RUNNER_PORT: '19001',
    HARNESSRUN_CLI_GRANT: 'payload.sig',
  });
});

test('relayHarnessRunCLI forwards authorized JSON body and rejects closed windows', async () => {
  let receivedAuth = '';
  let receivedPath = '';
  let receivedBody = '';
  const upstream = createServer((req, res) => {
    receivedAuth = req.headers.authorization ?? '';
    receivedPath = req.url ?? '';
    const chunks = [];
    req.on('data', (c) => chunks.push(c));
    req.on('end', () => {
      receivedBody = Buffer.concat(chunks).toString('utf8');
      res.writeHead(200, { 'content-type': 'application/json' });
      res.end(JSON.stringify({ ok: true }));
    });
  });
  await new Promise((resolve) => upstream.listen(0, '127.0.0.1', resolve));
  const upstreamPort = upstream.address().port;

  let windowOpen = true;
  const proxy = createServer((req, res) => {
    const chunks = [];
    req.on('data', (c) => chunks.push(c));
    req.on('end', () => {
      void relayHarnessRunCLI(
        req.url ?? '',
        res,
        `http://127.0.0.1:${upstreamPort}`,
        'payload.sig',
        Buffer.concat(chunks),
        () => windowOpen,
      );
    });
  });
  await new Promise((resolve) => proxy.listen(0, '127.0.0.1', resolve));
  const proxyPort = proxy.address().port;

  try {
    const ok = await fetch(`http://127.0.0.1:${proxyPort}/harnessrun-cli/todo/list`, {
      method: 'POST',
      headers: { 'content-type': 'application/json' },
      body: JSON.stringify({ limit: 5 }),
    });
    assert.equal(ok.status, 200);
    assert.deepEqual(await ok.json(), { ok: true });
    assert.equal(receivedAuth, 'Bearer payload.sig');
    assert.equal(receivedPath, '/api/internal/v1/harnessrun-cli/todo/list');
    assert.equal(receivedBody, '{"limit":5}');

    windowOpen = false;
    const closed = await fetch(`http://127.0.0.1:${proxyPort}/harnessrun-cli/todo/list`, {
      method: 'POST',
      headers: { 'content-type': 'application/json' },
      body: '{}',
    });
    assert.equal(closed.status, 403);
  } finally {
    proxy.close();
    upstream.close();
  }
});
