import { request as httpRequest, type IncomingMessage, type ServerResponse } from 'node:http';
import { request as httpsRequest } from 'node:https';
import { Readable } from 'node:stream';
import { pipeline } from 'node:stream/promises';

export const videoCLIPath = '/harnessrun-cli/media/video';

const HARNESSRUN_CLI_PATH = /^\/harnessrun-cli\/[a-z0-9-]+\/[a-z0-9-]+$/;

export function isHarnessRunCLIPath(url: string | undefined): url is string {
  return typeof url === 'string' && HARNESSRUN_CLI_PATH.test(url);
}

export function harnessrunCLIShellEnvironment(port: number, grant: string): Record<string, string> {
  return { HARNESSRUN_CLI_RUNNER_PORT: String(port), HARNESSRUN_CLI_GRANT: grant };
}

function harnessrunCLITimeoutMS(path: string): number {
  if (path === '/harnessrun-cli/media/image' || path === '/harnessrun-cli/media/edit-image') return 350_000;
  if (path === videoCLIPath) return 30 * 60_000 + 20_000;
  if (path.startsWith('/harnessrun-cli/xhs/')) return 455_000;
  return 30_000;
}

async function* responseChunks(stream: ReadableStream<Uint8Array>) {
  const reader = stream.getReader();
  try {
    while (true) {
      const next = await reader.read();
      if (next.done) return;
      yield next.value;
    }
  } finally {
    await reader.cancel();
    reader.releaseLock();
  }
}

function requestVideo(
  target: string,
  headers: Record<string, string>,
  payload: Buffer,
  signal: AbortSignal,
): Promise<IncomingMessage> {
  // fetch has a five-minute response-header timeout independent of its signal.
  const url = new URL(target);
  const send = url.protocol === 'https:' ? httpsRequest : httpRequest;
  return new Promise((resolve, reject) => {
    const request = send(url, { method: 'POST', headers, signal }, resolve);
    request.once('error', reject);
    request.end(payload);
  });
}

export async function relayHarnessRunCLI(
  path: string,
  response: ServerResponse,
  backend: string,
  grant: string,
  payload: Buffer,
  current: () => boolean,
): Promise<void> {
  const headers = { 'content-type': 'application/json', 'cache-control': 'no-store' };
  if (!isHarnessRunCLIPath(path)) {
    response.writeHead(404, headers).end('{"error":{"code":"not_found","message":"未知命令路径"}}');
    return;
  }
  const target = backend + '/api/internal/v1' + path;
  const requestHeaders = {
    authorization: 'Bearer ' + grant,
    'content-type': 'application/json',
    accept: 'application/json',
  };
  const timeout = AbortSignal.timeout(harnessrunCLITimeoutMS(path));
  const denyClosed = () =>
    response
      .writeHead(403, headers)
      .end('{"error":{"code":"execution_window_closed","message":"当前执行窗口已关闭"}}');
  if (path === videoCLIPath) {
    const client = new AbortController();
    const disconnect = () => {
      if (!response.writableEnded) client.abort();
    };
    response.once('close', disconnect);
    try {
      const signal = AbortSignal.any([timeout, client.signal]);
      const upstream = await requestVideo(target, requestHeaders, payload, signal);
      if (!current()) {
        upstream.destroy();
        denyClosed();
        return;
      }
      response.writeHead(upstream.statusCode ?? 502, headers);
      await pipeline(upstream, response);
    } finally {
      response.off('close', disconnect);
    }
    return;
  }
  const upstream = await fetch(target, {
    method: 'POST',
    headers: requestHeaders,
    body: new Uint8Array(payload),
    redirect: 'error',
    signal: timeout,
  });
  if (!current()) {
    await upstream.body?.cancel();
    denyClosed();
    return;
  }
  response.writeHead(upstream.status, headers);
  if (upstream.body) {
    await pipeline(Readable.from(responseChunks(upstream.body)), response);
  } else {
    response.end('{}');
  }
}
