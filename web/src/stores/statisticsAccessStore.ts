import { create } from 'zustand';
import type { StatisticsAccess } from '@app-types/traffic';
import { fetchStatisticsAccess } from '@lib/statisticsApi';
import { isCanceledRequestError } from '@utils/errors';

type StatisticsAccessLoad =
  | { status: 'idle'; access: null; error: null; fetchedAt: null }
  | {
      status: 'loading';
      access: StatisticsAccess | null;
      error: null;
      fetchedAt: number | null;
    }
  | { status: 'ready'; access: StatisticsAccess; error: null; fetchedAt: number }
  | {
      status: 'error';
      access: StatisticsAccess | null;
      error: unknown;
      fetchedAt: number | null;
    };

interface StatisticsAccessState {
  load: StatisticsAccessLoad;
}

const initialStatisticsAccessLoad: StatisticsAccessLoad = {
  status: 'idle',
  access: null,
  error: null,
  fetchedAt: null,
};

const readyLoad = (access: StatisticsAccess, fetchedAt: number): StatisticsAccessLoad => ({
  status: 'ready',
  access,
  error: null,
  fetchedAt,
});

const cachedLoad = (current: StatisticsAccessLoad): StatisticsAccessLoad =>
  current.access && current.fetchedAt !== null
    ? readyLoad(current.access, current.fetchedAt)
    : initialStatisticsAccessLoad;

const errorLoad = (current: StatisticsAccessLoad, error: unknown): StatisticsAccessLoad => ({
  status: 'error',
  access: current.access,
  error,
  fetchedAt: current.fetchedAt,
});

export const useStatisticsAccessStore = create<StatisticsAccessState>()(() => ({
  load: initialStatisticsAccessLoad,
}));

const finishLoad = (
  requestId: number,
  settle: (current: StatisticsAccessLoad) => StatisticsAccessLoad,
): void => {
  if (inFlight?.id !== requestId) return;
  // A settings write can publish newer permissions while the GET is still pending.
  useStatisticsAccessStore.setState((state) =>
    state.load.status === 'loading' ? { load: settle(state.load) } : state,
  );
};

const updateStatisticsAccessCache = (patch: Partial<StatisticsAccess>): void => {
  const access = useStatisticsAccessStore.getState().load.access;
  if (!access) return;
  useStatisticsAccessStore.setState({
    load: readyLoad({ ...access, ...patch }, Date.now()),
  });
};

export const cacheHistoryGuestAccess = (
  mode: StatisticsAccess['history_guest_access_mode'],
): void =>
  updateStatisticsAccessCache({
    history_guest_access_mode: mode,
  });

export const cacheTrafficGuestAccess = (
  mode: StatisticsAccess['traffic_guest_access_mode'],
): void =>
  updateStatisticsAccessCache({
    traffic_guest_access_mode: mode,
  });

export const cachePVEGuestAccess = (visible: boolean): void =>
  updateStatisticsAccessCache({ pve_guest_visible: visible });

export const resetStatisticsAccessStore = (): void => {
  inFlight?.controller.abort();
  inFlight = null;
  useStatisticsAccessStore.setState({ load: initialStatisticsAccessLoad });
};

const accessCacheTtlMs = 30000;

type StatisticsAccessRequest = {
  id: number;
  controller: AbortController;
  promise: Promise<StatisticsAccess>;
};

let nextRequestId = 0;
let inFlight: StatisticsAccessRequest | null = null;

const abortSignalError = (): DOMException =>
  new DOMException('The operation was aborted.', 'AbortError');

const withAbortSignal = <T>(promise: Promise<T>, signal?: AbortSignal): Promise<T> => {
  if (!signal) return promise;
  if (signal.aborted) return Promise.reject(abortSignalError());

  return new Promise<T>((resolve, reject) => {
    const cleanup = () => {
      signal.removeEventListener('abort', abort);
    };
    const abort = () => {
      cleanup();
      reject(abortSignalError());
    };

    signal.addEventListener('abort', abort, { once: true });
    promise.then(
      (value) => {
        cleanup();
        resolve(value);
      },
      (error) => {
        cleanup();
        reject(error);
      },
    );
  });
};

const runRequest = async (requestId: number, signal: AbortSignal): Promise<StatisticsAccess> => {
  try {
    const next = await fetchStatisticsAccess({ signal });
    finishLoad(requestId, () => readyLoad(next, Date.now()));
    return next;
  } catch (error) {
    finishLoad(requestId, (current) =>
      isCanceledRequestError(error) ? cachedLoad(current) : errorLoad(current, error),
    );
    throw error;
  } finally {
    if (inFlight?.id === requestId) {
      inFlight = null;
    }
  }
};

export const refreshStatisticsAccess = async (
  params: { signal?: AbortSignal } = {},
): Promise<StatisticsAccess> => {
  if (params.signal?.aborted) {
    return Promise.reject(abortSignalError());
  }
  if (inFlight) {
    return withAbortSignal(inFlight.promise, params.signal);
  }

  const requestId = ++nextRequestId;
  const controller = new AbortController();
  useStatisticsAccessStore.setState(({ load }) => ({
    load: { ...load, status: 'loading', error: null },
  }));
  const promise = runRequest(requestId, controller.signal);

  inFlight = { id: requestId, controller, promise };
  return withAbortSignal(promise, params.signal);
};

export const ensureStatisticsAccess = async (
  params: { signal?: AbortSignal } = {},
): Promise<StatisticsAccess> => {
  const { load } = useStatisticsAccessStore.getState();
  if (load.status === 'ready' && Date.now() - load.fetchedAt <= accessCacheTtlMs) {
    return load.access;
  }
  return refreshStatisticsAccess(params);
};
