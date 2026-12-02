import { afterEach, describe, expect, it, vi } from 'vitest';
import ajax, { AjaxError } from './ajax';

describe('ajax', () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it.each([
    ['get', 'GET'],
    ['post', 'POST'],
    ['put', 'PUT'],
    ['delete', 'DELETE'],
  ] as const)('sends %s requests', async (method, expectedMethod) => {
    const fetch = vi.fn().mockResolvedValue(
      new Response('{"ok":true}', {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      }),
    );
    vi.stubGlobal('fetch', fetch);

    await ajax[method]('/api/test');

    expect(fetch).toHaveBeenCalledWith('/api/test', {
      method: expectedMethod,
      headers: { Accept: 'application/json, text/plain, */*' },
    });
  });

  it('serializes request data and parses the JSON response', async () => {
    const fetch = vi.fn().mockResolvedValue(
      new Response('{"saved":true}', { status: 200 }),
    );
    vi.stubGlobal('fetch', fetch);

    const response = await ajax.post('/api/test', { name: 'watchlist' });

    expect(fetch).toHaveBeenCalledWith('/api/test', {
      method: 'POST',
      headers: {
        Accept: 'application/json, text/plain, */*',
        'Content-Type': 'application/json',
      },
      body: '{"name":"watchlist"}',
    });
    expect(response.data).toEqual({ saved: true });
    expect(response.status).toBe(200);
  });

  it('rejects non-success responses with response details', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        new Response('{"message":"missing"}', {
          status: 404,
          statusText: 'Not Found',
        }),
      ),
    );

    const error = await ajax.get('/api/missing').catch((reason: unknown) => reason);

    expect(error).toBeInstanceOf(AjaxError);
    expect(error).toMatchObject({
      name: 'AjaxError',
      response: {
        data: { message: 'missing' },
        status: 404,
        statusText: 'Not Found',
      },
    });
  });
});
