import type { Group, NodeDeploy, ManagedNode, UpdateNodeInput } from '@app-types/api';
import type {
  AlertChannel,
  AlertEventList,
  AlertEventServerList,
  AlertEventStatusFilter,
  AlertEventSummaryList,
  AlertSettings,
  AlertRule,
  AlertRuleInput,
  AlertMounts,
  DashUpdateChannel,
  EmailConfig,
  SystemSettings,
  TelegramBotConfig,
  TelegramMtprotoConfig,
  ThemePackage,
  WebhookConfig,
} from '@app-types/admin';
import { apiControlTimeoutMs, apiFetch } from './api';

export const fetchGroupList = (params: { signal?: AbortSignal } = {}) =>
  apiFetch<Group[]>('/admin/groups', {
    method: 'GET',
    signal: params.signal,
  });

export const createGroup = (input: { name: string; remark?: string }) =>
  apiFetch('/admin/groups', {
    method: 'POST',
    json: input,
    responseType: 'empty',
  });

export const updateGroup = (id: number, input: { name?: string; remark?: string }) =>
  apiFetch(`/admin/groups/${id}`, {
    method: 'PATCH',
    json: input,
    responseType: 'empty',
  });

export const deleteGroup = (id: number) =>
  apiFetch(`/admin/groups/${id}`, {
    method: 'DELETE',
    responseType: 'empty',
  });

export const fetchNodes = (params: { signal?: AbortSignal } = {}) =>
  apiFetch<ManagedNode[]>('/admin/nodes', {
    method: 'GET',
    signal: params.signal,
  });

export const createNode = () =>
  apiFetch('/admin/nodes', {
    method: 'POST',
    responseType: 'empty',
  });

export const updateNode = (id: number, input: UpdateNodeInput) =>
  apiFetch(`/admin/nodes/${id}`, {
    method: 'PATCH',
    json: input,
    responseType: 'empty',
  });

export const requestNodeUpgrade = (id: number) =>
  apiFetch(`/admin/nodes/${id}/upgrade`, {
    method: 'POST',
    responseType: 'empty',
  });

export interface NodeTrafficRebuildStatus {
  server_id: number;
  status: 'idle' | 'running' | 'completed' | 'failed';
  running: boolean;
  code?: string;
  started_at?: string;
  finished_at?: string;
  error?: string;
}

export const fetchTrafficRebuild = (signal?: AbortSignal) =>
  apiFetch<NodeTrafficRebuildStatus>('/admin/nodes/traffic/rebuild', {
    method: 'GET',
    signal,
    timeoutMs: apiControlTimeoutMs,
  });

export const rebuildNodeTraffic = (id: number, signal?: AbortSignal) =>
  apiFetch<NodeTrafficRebuildStatus>(`/admin/nodes/${id}/traffic/rebuild`, {
    method: 'POST',
    signal,
  });

export const deleteNode = (id: number) =>
  apiFetch(`/admin/nodes/${id}`, {
    method: 'DELETE',
    responseType: 'empty',
  });

export const fetchNodeDeploy = (params: { signal?: AbortSignal } = {}) =>
  apiFetch<NodeDeploy>('/admin/nodes/deploy', {
    method: 'GET',
    signal: params.signal,
  });

export const updateNodesDisplayOrder = (ids: number[]) =>
  apiFetch('/admin/nodes/display-order', {
    method: 'PUT',
    json: { ids },
    responseType: 'empty',
  });

export const updateNodesTrafficP95 = (ids: number[], enabled: boolean) =>
  apiFetch('/admin/nodes/traffic-p95', {
    method: 'PATCH',
    json: { ids, enabled },
    responseType: 'empty',
  });

export const fetchAlertRules = (params: { signal?: AbortSignal } = {}) =>
  apiFetch<AlertRule[]>('/admin/alerts/rules', {
    method: 'GET',
    signal: params.signal,
  });

export type CreateAlertRuleInput = AlertRuleInput;
type UpdateAlertRuleInput = Partial<AlertRuleInput>;

export const createAlertRule = (input: CreateAlertRuleInput) =>
  apiFetch('/admin/alerts/rules', {
    method: 'POST',
    json: input,
    responseType: 'empty',
  });

export const updateAlertRule = (id: number, input: UpdateAlertRuleInput) =>
  apiFetch(`/admin/alerts/rules/${id}`, {
    method: 'PATCH',
    json: input,
    responseType: 'empty',
  });

export const deleteAlertRule = (id: number) =>
  apiFetch(`/admin/alerts/rules/${id}`, {
    method: 'DELETE',
    responseType: 'empty',
  });

export const fetchAlertMounts = (params: { signal?: AbortSignal } = {}) =>
  apiFetch<AlertMounts>('/admin/alerts/mounts', {
    method: 'GET',
    signal: params.signal,
  });

export const updateAlertMounts = (input: {
  rule_ids: number[];
  server_ids: number[];
  mounted: boolean;
}) =>
  apiFetch('/admin/alerts/mounts', {
    method: 'PUT',
    json: input,
    responseType: 'empty',
  });

export const fetchAlertSettings = (params: { signal?: AbortSignal } = {}) =>
  apiFetch<AlertSettings>('/admin/alerts/settings', {
    method: 'GET',
    signal: params.signal,
  });

export const updateAlertSettings = (input: { enabled: boolean; channel_ids: number[] }) =>
  apiFetch('/admin/alerts/settings', {
    method: 'PUT',
    json: input,
    responseType: 'empty',
  });

interface FetchAlertEventsParams {
  serverId?: number;
  status?: AlertEventStatusFilter;
  metric?: string;
  from?: string;
  to?: string;
  cursor?: string;
  limit?: number;
  signal?: AbortSignal;
}

const alertEventSearchParams = (params: FetchAlertEventsParams): URLSearchParams => {
  const search = new URLSearchParams();
  if (params.serverId && params.serverId > 0) search.set('server_id', String(params.serverId));
  if (params.status) search.set('status', params.status);
  if (params.metric) search.set('metric', params.metric);
  if (params.from) search.set('from', params.from);
  if (params.to) search.set('to', params.to);
  if (params.cursor) search.set('cursor', params.cursor);
  if (params.limit && params.limit > 0) search.set('limit', String(params.limit));
  return search;
};

export const fetchAlertEvents = (params: FetchAlertEventsParams = {}) => {
  const search = alertEventSearchParams(params);
  const query = search.toString();
  const suffix = query ? `?${query}` : '';
  return apiFetch<AlertEventList>(`/admin/alerts/events${suffix}`, {
    method: 'GET',
    signal: params.signal,
  });
};

export const fetchAlertEventSummary = (params: { signal?: AbortSignal } = {}) =>
  apiFetch<AlertEventSummaryList>('/admin/alerts/events/summary', {
    method: 'GET',
    signal: params.signal,
  });

export const fetchAlertEventServers = (params: { signal?: AbortSignal } = {}) =>
  apiFetch<AlertEventServerList>('/admin/alerts/events/servers', {
    method: 'GET',
    signal: params.signal,
  });

interface BaseAlertChannelInput {
  name: string;
  enabled: boolean;
}

export type AlertChannelInput =
  | (BaseAlertChannelInput & {
      type: 'telegram';
      config: TelegramBotConfig | TelegramMtprotoConfig;
    })
  | (BaseAlertChannelInput & {
      type: 'email';
      config: EmailConfig;
    })
  | (BaseAlertChannelInput & {
      type: 'webhook';
      config: WebhookConfig;
    });

export const fetchAlertChannels = (params: { signal?: AbortSignal } = {}) =>
  apiFetch<AlertChannel[]>('/admin/alerts/channels', {
    method: 'GET',
    signal: params.signal,
  });

export const createAlertChannel = (input: AlertChannelInput) =>
  apiFetch('/admin/alerts/channels', {
    method: 'POST',
    json: input,
    responseType: 'empty',
  });

export const updateAlertChannel = (id: number, input: AlertChannelInput) =>
  apiFetch(`/admin/alerts/channels/${id}`, {
    method: 'PUT',
    json: input,
    responseType: 'empty',
  });

export const updateAlertChannelEnabled = (id: number, input: { enabled: boolean }) =>
  apiFetch(`/admin/alerts/channels/${id}/enabled`, {
    method: 'PUT',
    json: input,
    responseType: 'empty',
  });

export const testAlertChannel = (id: number, input: { title?: string; message?: string } = {}) =>
  apiFetch(`/admin/alerts/channels/${id}/test`, {
    method: 'POST',
    json: input,
    responseType: 'empty',
  });

export const deleteAlertChannel = (id: number) =>
  apiFetch(`/admin/alerts/channels/${id}`, {
    method: 'DELETE',
    responseType: 'empty',
  });

interface AlertMtprotoCodeResult {
  login_id: string;
  timeout?: number;
}

interface AlertMtprotoVerifyResult {
  password_required: boolean;
}

interface AlertMtprotoPingResult {
  valid: boolean;
  reason?: 'not_logged_in' | 'invalid_session';
}

export const requestAlertMtprotoCode = (channelId: number) =>
  apiFetch<AlertMtprotoCodeResult>('/admin/alerts/channels/telegram/mtproto/code', {
    method: 'POST',
    json: { channel_id: channelId },
  });

export const verifyAlertMtprotoCode = (input: { login_id: string; code: string }) =>
  apiFetch<AlertMtprotoVerifyResult>('/admin/alerts/channels/telegram/mtproto/verify', {
    method: 'POST',
    json: input,
    responseType: 'jsonOrEmpty',
  });

export const submitAlertMtprotoPassword = (input: { login_id: string; password: string }) =>
  apiFetch('/admin/alerts/channels/telegram/mtproto/password', {
    method: 'POST',
    json: input,
    responseType: 'empty',
  });

export const pingAlertMtproto = (channelId: number) =>
  apiFetch<AlertMtprotoPingResult>('/admin/alerts/channels/telegram/mtproto/ping', {
    method: 'POST',
    json: { channel_id: channelId },
  });

export const fetchSystemSettings = (params: { signal?: AbortSignal } = {}) =>
  apiFetch<SystemSettings>('/admin/system/settings', {
    method: 'GET',
    signal: params.signal,
  });

export const updateSystemSettings = (input: Partial<SystemSettings>) =>
  apiFetch('/admin/system/settings', {
    method: 'PATCH',
    json: input,
    responseType: 'empty',
  });

interface DashReleaseNotesDocument {
  source_url: string;
  html: string;
}

export type DashUpdateAction = 'update' | 'reinstall';
export type DashUpdateStatusValue = 'idle' | 'running' | 'completed' | 'failed';
export type DashUpdateVersionStatus = 'available' | 'current' | 'ahead' | 'unknown';

const dashUpdateStartTimeoutMs = 35_000;

export interface DashUpdateStatus {
  id?: string;
  status: DashUpdateStatusValue;
  action?: DashUpdateAction;
  channel?: DashUpdateChannel;
  target_version?: string;
  phase?:
    | 'queued'
    | 'locked'
    | 'download'
    | 'validate'
    | 'prepared'
    | 'stopping'
    | 'switching'
    | 'migrating'
    | 'starting'
    | 'cleanup'
    | 'done';
  failure_code?: string;
  recovery_path?: string;
  started_at?: string;
  finished_at?: string;
  exit_code?: number;
  log_tail?: string;
  available: boolean;
  unavailable_reason?: string;
}

export interface DashUpdateCheck {
  current_version: string;
  current_channel?: DashUpdateChannel;
  target_channel: DashUpdateChannel;
  latest_version: string;
  install_revision: string;
  version_status: DashUpdateVersionStatus;
  bundled_node_version: string;
}

export const fetchDashReleaseNotes = (params: { lang: 'zh' | 'en'; signal?: AbortSignal }) => {
  const query = `?lang=${encodeURIComponent(params.lang)}`;
  return apiFetch<DashReleaseNotesDocument>(`/admin/system/dash-update/release-notes${query}`, {
    method: 'GET',
    signal: params.signal,
    timeoutMs: apiControlTimeoutMs,
  });
};

export const fetchDashUpdateStatus = (params: { signal?: AbortSignal } = {}) =>
  apiFetch<DashUpdateStatus>('/admin/system/dash-update/status', {
    method: 'GET',
    signal: params.signal,
    timeoutMs: apiControlTimeoutMs,
  });

export const fetchDashUpdateCheck = (params: {
  channel: DashUpdateChannel;
  signal?: AbortSignal;
}) =>
  apiFetch<DashUpdateCheck>(
    `/admin/system/dash-update/check?channel=${encodeURIComponent(params.channel)}`,
    {
      method: 'GET',
      signal: params.signal,
      timeoutMs: apiControlTimeoutMs,
    },
  );

export const runDashUpdate = (
  input: {
    action: DashUpdateAction;
    channel: DashUpdateChannel;
    lang: 'zh' | 'en';
    target_version: string;
    expected_current_version: string;
    expected_install_revision: string;
  },
  params: { signal?: AbortSignal } = {},
) =>
  apiFetch<DashUpdateStatus>('/admin/system/dash-update/run', {
    method: 'POST',
    json: input,
    signal: params.signal,
    timeoutMs: dashUpdateStartTimeoutMs,
  });

export interface ThemeOverrides {
  enabled: boolean;
  css: string;
}

export const fetchThemeOverrides = (signal: AbortSignal) =>
  apiFetch<ThemeOverrides>('/admin/system/theme-css', { signal });

export const saveThemeOverrides = (overrides: ThemeOverrides) =>
  apiFetch('/admin/system/theme-css', { method: 'PUT', json: overrides, responseType: 'empty' });

export const fetchThemePackages = (params: { signal?: AbortSignal } = {}) =>
  apiFetch<ThemePackage[]>('/admin/system/themes', {
    method: 'GET',
    signal: params.signal,
  });

export const uploadThemePackage = (file: File) => {
  const form = new FormData();
  form.append('file', file);
  return apiFetch<ThemePackage>('/admin/system/themes/upload', {
    method: 'POST',
    body: form,
  });
};

export const applyThemePackage = (id: string) =>
  apiFetch(`/admin/system/themes/${id}/apply`, {
    method: 'POST',
    responseType: 'empty',
  });

export const deleteThemePackage = (id: string) =>
  apiFetch(`/admin/system/themes/${id}`, {
    method: 'DELETE',
    responseType: 'empty',
  });
