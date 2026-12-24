// Optional CPAMP 1.14.14 host-side adapter. This runs in the authenticated
// manager, never in the plugin iframe. Keep the capability deliberately small.
import { useAuthStore } from '@/stores/useAuthStore';
import { normalizeApiBase } from '@/utils/connection';

const hostKey = '__CPAMP_PLUGIN_HOST__';
const pagePath = '/v0/resource/plugins/cpa-queue/dashboard';
const configPath = '/v0/management/plugins/cpa-queue/config';
const statusPath = '/v0/management/cpa-queue/status';
const directoryPath = '/v0/management/cpa-queue/accounts';
const allowedFields = new Set([
  'max_concurrency',
  'max_account_concurrency',
  'max_queue',
  'wait_timeout',
  'timezone',
  'caller_aliases',
]);

function validPatch(body: unknown): body is string {
  if (typeof body !== 'string' || body.length > 512 * 1024) return false;
  let data: unknown;
  try {
    data = JSON.parse(body);
  } catch {
    return false;
  }
  if (!data || typeof data !== 'object' || Array.isArray(data)) return false;
  const fields = Object.entries(data);
  return (
    fields.length > 0 &&
    fields.every(([name, value]) => {
      if (!allowedFields.has(name)) return false;
      if (name.startsWith('max_'))
        return (
          Number.isInteger(value) && value >= (name === 'max_concurrency' ? 1 : 0) && value <= 1000
        );
      if (name === 'wait_timeout')
        return (
          typeof value === 'string' && /^\d{1,5}ms$/.test(value) && parseInt(value, 10) <= 30000
        );
      if (name === 'timezone')
        return typeof value === 'string' && value.length > 0 && value.length <= 80;
      return (
        value === null ||
        (typeof value === 'object' &&
          !Array.isArray(value) &&
          Object.entries(value).every(
            ([k, v]) => /^[a-f0-9]{12}$/.test(k) && typeof v === 'string' && v.length <= 96
          ))
      );
    })
  );
}

type Input = { target?: unknown; path?: unknown; method?: unknown; body?: unknown };

export function attachQueueHost(iframe: HTMLIFrameElement) {
  const origin = window.location.origin;
  if (window.top !== window || hostKey in window || iframe.src !== origin + pagePath) return;
  const initial = useAuthStore.getState();
  // Only manager_embedded sessions hold a CPAMP admin credential. Never
  // forward a direct CPA key through an HTTP panel or across origins.
  if (
    initial.sessionMode !== 'manager_embedded' ||
    !initial.isAuthenticated ||
    !initial.supportsPlugin ||
    initial.connectionStatus !== 'connected' ||
    !initial.managementKey ||
    normalizeApiBase(initial.apiBase) !== origin ||
    normalizeApiBase(initial.sessionPanelBase) !== origin
  )
    return;

  const lifecycle = new AbortController();
  const current = () => {
    const state = useAuthStore.getState();
    return (
      !lifecycle.signal.aborted &&
      state.isAuthenticated &&
      state.supportsPlugin &&
      state.sessionMode === 'manager_embedded' &&
      state.connectionStatus === 'connected' &&
      state.managementKey === initial.managementKey &&
      state.apiBase === initial.apiBase &&
      state.sessionPanelBase === initial.sessionPanelBase
    );
  };
  const authorized = (caller: unknown) => {
    try {
      return (
        current() &&
        iframe.isConnected &&
        iframe.ownerDocument === window.document &&
        iframe.contentWindow === caller &&
        iframe.contentDocument?.URL === origin + pagePath &&
        iframe.src === origin + pagePath &&
        !iframe.hasAttribute('srcdoc') &&
        window.location.hash.split('?')[0] === '#/plugin-pages/cpa-queue/0'
      );
    } catch {
      return false;
    }
  };
  const denied = () => new Error('Queue host access unavailable');
  const api = Object.freeze({
    version: 1,
    getBridgeContext(caller: unknown) {
      return authorized(caller)
        ? {
            version: 1,
            pluginId: 'cpa-queue',
            mode: 'full-web',
            capabilities: ['config', 'plugin-routes', 'host-request'],
          }
        : null;
    },
    async request(caller: unknown, input: Input) {
      if (!authorized(caller)) throw denied();
      const doc = iframe.contentDocument;
      const { target, method = 'GET', path, body } = input;
      const readQueue =
        target === 'route' && method === 'GET' && (path === statusPath || path === directoryPath);
      const readConfig = target === 'config' && method === 'GET' && path === undefined;
      const writeConfig = target === 'config' && method === 'PATCH' && path === undefined;
      if (writeConfig ? !validPatch(body) : !(readQueue || readConfig) || body !== undefined)
        throw denied();
      if (!authorized(caller) || doc !== iframe.contentDocument) throw denied();

      // No caller-supplied URL, headers, credentials, or redirect destination.
      const response = await fetch(readQueue ? path : configPath, {
        method: writeConfig ? 'PATCH' : 'GET',
        mode: 'same-origin',
        credentials: 'omit',
        cache: 'no-store',
        redirect: 'error',
        referrerPolicy: 'no-referrer',
        signal: AbortSignal.any([lifecycle.signal, AbortSignal.timeout(10000)]),
        headers: {
          Authorization: 'Bearer ' + initial.managementKey,
          ...(writeConfig ? { 'Content-Type': 'application/json' } : {}),
        },
        body: writeConfig ? (body as string) : undefined,
      });
      const text = response.ok && !writeConfig ? await response.text() : '';
      if (!authorized(caller) || doc !== iframe.contentDocument) throw denied();
      return { ok: response.ok, status: response.status, body: text };
    },
  });
  const detach = () => {
    lifecycle.abort();
    if (Object.getOwnPropertyDescriptor(window, hostKey)?.value === api) {
      Reflect.deleteProperty(window, hostKey);
    }
  };
  Object.defineProperty(window, hostKey, { value: api, configurable: true });
  const unsubscribe = useAuthStore.subscribe(() => {
    if (!current()) detach();
  });
  return () => {
    unsubscribe();
    detach();
  };
}
