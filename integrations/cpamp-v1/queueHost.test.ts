import { afterEach, describe, expect, it, vi } from 'vitest';
import { attachQueueHost } from './queueHost';

const origin = 'https://panel.example.invalid';
const page = origin + '/v0/resource/plugins/cpa-queue/dashboard';
const status = '/v0/management/cpa-queue/status';
const config = '/v0/management/plugins/cpa-queue/config';
const admin = 'synthetic-session';
const state = {
  sessionMode: 'manager_embedded',
  connectionStatus: 'connected',
  isAuthenticated: true,
  supportsPlugin: true,
  managementKey: admin,
  apiBase: origin,
  sessionPanelBase: origin,
};

const store = vi.hoisted(() => ({ getState: vi.fn(), subscribe: vi.fn() }));
vi.mock('@/stores/useAuthStore', () => ({ useAuthStore: store }));

type Host = {
  request: (caller: object, req: object) => Promise<{ ok: boolean; status: number; body: string }>;
  getBridgeContext: (caller: object) => unknown;
};

function setup(changes = {}) {
  const frame = {
    src: page,
    contentDocument: { URL: page },
    contentWindow: {},
    isConnected: true,
    ownerDocument: {},
    hasAttribute: () => false,
  };
  const panel: {
    location: { origin: string; hash: string };
    document: object;
    top?: object;
    __CPAMP_PLUGIN_HOST__?: Host;
  } = {
    location: { origin, hash: '#/plugin-pages/cpa-queue/0' },
    document: frame.ownerDocument,
  };
  panel.top = panel;
  vi.stubGlobal('window', panel);
  const fetcher = vi.fn(async (_url: string, _options: RequestInit) => new Response('{}'));
  vi.stubGlobal('fetch', fetcher);
  store.getState.mockReturnValue({ ...state, ...changes });
  const unsubscribe = vi.fn();
  store.subscribe.mockReturnValue(unsubscribe);
  const cleanup = attachQueueHost(frame as unknown as HTMLIFrameElement);
  return {
    host: panel.__CPAMP_PLUGIN_HOST__!,
    fetcher,
    frame,
    panel,
    caller: frame.contentWindow,
    cleanup,
    unsubscribe,
  };
}

afterEach(() => {
  vi.unstubAllGlobals();
  vi.clearAllMocks();
});

describe('CPA Queue host permissions', () => {
  it.each([
    { sessionMode: 'direct' },
    { isAuthenticated: false },
    { supportsPlugin: false },
    { connectionStatus: 'disconnected' },
    { managementKey: '' },
    { apiBase: 'https://other.example.invalid' },
    { sessionPanelBase: 'https://other.example.invalid' },
  ])('requires a connected local manager session %o', (changes) => {
    expect(setup(changes).host).toBeUndefined();
  });

  it('denies malformed JSON patches before forwarding them', async () => {
    const { host, caller, fetcher } = setup();
    await expect(
      host.request(caller, { target: 'config', method: 'PATCH', body: '{"max_queue":' })
    ).rejects.toThrow('Queue host access unavailable');
    expect(fetcher).not.toHaveBeenCalled();
  });

  it('authorizes only status and plugin settings for the current queue document', async () => {
    const { host, caller, fetcher, frame, cleanup, unsubscribe } = setup();
    const ctx = host.getBridgeContext(caller);
    expect(ctx).toMatchObject({ pluginId: 'cpa-queue', mode: 'full-web' });
    expect(JSON.stringify(ctx)).not.toContain(admin);
    expect(host.getBridgeContext({})).toBeNull();
    await expect(host.request({}, { target: 'config' })).rejects.toThrow();
    for (const req of [
      { target: 'config', path: status },
      { target: 'config', method: 'DELETE' },
      { target: 'config', method: 'PATCH', body: '{"enabled":true}' },
      { target: 'config', method: 'PATCH', body: '{"max_queue":-1}' },
      { target: 'config', method: 'PATCH', body: '{"wait_timeout":"36000ms"}' },
      { target: 'config', method: 'PATCH', body: '{"account_aliases":{"private":"x"}}' },
      { target: 'route', path: '/v0/management/other' },
      { target: 'route', method: 'PATCH', path: status },
      { target: 'route', path: status + '?secret' },
    ])
      await expect(host.request(caller, req)).rejects.toThrow();
    expect(fetcher).not.toHaveBeenCalled();
    const response = await host.request(caller, {
      target: 'route',
      path: status,
      headers: { Authorization: 'ignore' },
    });
    expect(response).toEqual({ ok: true, status: 200, body: '{}' });
    await host.request(caller, { target: 'config' });
    const body = JSON.stringify({
      max_concurrency: 20,
      max_account_concurrency: 10,
      max_queue: 10,
      wait_timeout: '15000ms',
      timezone: 'UTC',
      caller_aliases: null,
    });
    expect((await host.request(caller, { target: 'config', method: 'PATCH', body })).body).toBe('');
    expect(fetcher.mock.calls.map(([path]) => path)).toEqual([status, config, config]);
    for (const [, opts] of fetcher.mock.calls) {
      expect(opts).toMatchObject({
        mode: 'same-origin',
        credentials: 'omit',
        redirect: 'error',
        headers: { Authorization: 'Bearer ' + admin },
      });
    }
    expect(fetcher.mock.calls[2][1]).toMatchObject({ method: 'PATCH', body });
    const directory = '/v0/management/cpa-queue/accounts';
    await host.request(caller, { target: 'route', path: directory });
    expect(fetcher.mock.calls[3][0]).toBe(directory);
    frame.contentDocument.URL = origin + '/elsewhere';
    expect(host.getBridgeContext(caller)).toBeNull();
    cleanup?.();
    expect(unsubscribe).toHaveBeenCalledOnce();
  });

  it('drops late responses when the frame navigates or the manager signs out', async () => {
    const { host, caller, frame, panel, fetcher } = setup();
    const late = host.request(caller, { target: 'config' });
    frame.contentDocument = { URL: page };
    await expect(late).rejects.toThrow();
    panel.location.hash = '#/';
    expect(host.getBridgeContext(caller)).toBeNull();
    panel.location.hash = '#/plugin-pages/cpa-queue/0';
    const pending = host.request(caller, { target: 'config' });
    store.getState.mockReturnValue({ ...state, managementKey: '' });
    store.subscribe.mock.calls[0][0]();
    expect(fetcher.mock.calls[1][1].signal?.aborted).toBe(true);
    expect(panel.__CPAMP_PLUGIN_HOST__).toBeUndefined();
    await expect(pending).rejects.toThrow();
    await expect(host.request(caller, { target: 'config' })).rejects.toThrow();
  });
});
