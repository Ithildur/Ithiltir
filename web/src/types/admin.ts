import type { NodeVersion } from './api';
import type { SiteBrand } from './site';
import type { NodeTrafficDirectionMode, TrafficCycleMode } from './traffic';

export type AdminConsoleTab = 'nodes' | 'groups' | 'alerts' | 'system';

export type ISODateString = string;

export const nodeViews = ['grid', 'list', 'table'] as const;
export const nodeDetails = ['flip', 'expand', 'drawer', 'modal', 'page'] as const;
export type NodeViewMode = (typeof nodeViews)[number];
export type NodeDetailMode = (typeof nodeDetails)[number];
export type NodeRegion = 'identity' | 'metrics' | 'network' | 'load' | 'uptime' | 'actions';
export interface NodeLayout {
  view: NodeViewMode;
  details: NodeDetailMode;
  metrics: 'ring' | 'bar' | 'number' | 'trend';
  regions: NodeRegion[];
}
export interface ThemeDashboardSpec {
  navigation: 'topbar' | 'floating' | 'sidebar';
  width: 'contained' | 'fluid';
  regions: ('summary' | 'group-filter' | 'nodes')[];
  nodes: NodeLayout;
  summary: 'cards' | 'strip' | 'hidden';
  density: 'comfortable' | 'compact';
}

export interface ThemeLayout {
  admin: {
    navigation: 'sidebar' | 'topbar';
    frame: 'layered' | 'flat';
  };
  dashboard: ThemeDashboardSpec;
}

export interface ThemeManifest {
  format_version: 2;
  id: string;
  name: string;
  version: string;
  author: string;
  description: string;
  layout: ThemeLayout;
}

export interface ThemePackage extends ThemeManifest {
  deprecated: boolean;
  built_in: boolean;
  active: boolean;
  deletable: boolean;
  missing: boolean;
  broken: boolean;
  has_preview: boolean;
  created_at: ISODateString | null;
  updated_at: ISODateString | null;
}

export type HistoryGuestAccessMode = 'disabled' | 'by_node';
export type DashUpdateChannel = 'release' | 'prerelease';
export type DashUpdateMode = 'manual' | 'notify' | 'auto';

export interface SystemSettings extends SiteBrand {
  pve_guest_visible: boolean;
  pve_guest_names_visible: boolean;
  uptime_guest_visible: boolean;
  uptime_warning_sla: number;
  uptime_error_sla: number;
  history_guest_access_mode: HistoryGuestAccessMode;
  dash_update_channel: DashUpdateChannel;
  dash_update_mode: DashUpdateMode;
}

export interface NodeRow {
  pve: boolean;
  vmCPUThreshold: number;
  vmMemoryThreshold: number;
  vmMemoryEnabled: boolean;
  id: number;
  name: string;
  hostname: string;
  ip?: string | null;
  groupIds: number[];
  groupNames: string[];
  secret: string;
  tags: string[];
  version: NodeVersion;
  guestVisible: boolean;
  trafficP95Enabled: boolean;
  trafficCycleMode: TrafficCycleMode;
  trafficBillingStartDay: number;
  trafficBillingAnchorDate: string;
  trafficBillingTimezone: string;
  trafficDirectionMode: NodeTrafficDirectionMode;
  displayOrder: number;
}

type AlertRuleOperator = '>' | '>=' | '<' | '<=' | '==' | '!=';
export type AlertRuleThresholdMode = 'static' | 'core_plus';
type AlertEventStatus = 'open' | 'closed';
export type AlertEventStatusFilter = AlertEventStatus | 'all';

export interface AlertRuleInput {
  name: string;
  enabled: boolean;
  metric: string;
  operator: AlertRuleOperator;
  threshold: number;
  duration_sec: number;
  cooldown_min: number;
  threshold_mode: AlertRuleThresholdMode;
  threshold_offset: number;
}

export interface AlertRule extends AlertRuleInput {
  id: number;
  created_at: ISODateString;
  updated_at: ISODateString;
}

export type AlertChannelType = 'telegram' | 'email' | 'webhook';
export type AlertTelegramMode = 'bot' | 'mtproto';
export type AlertChannelDeliveryStatus = 'unknown' | 'healthy' | 'degraded' | 'disabled';

export interface AlertMountRule {
  id: number;
  name: string;
  metric: string;
  builtin: boolean;
  enabled: boolean;
  default_mounted: boolean;
}

interface AlertMountState {
  rule_id: number;
  mounted: boolean;
}

export interface AlertMountNode {
  id: number;
  name: string;
  hostname: string;
  ip?: string | null;
  group_ids: number[];
  mounts: AlertMountState[];
}

export interface AlertMounts {
  rules: AlertMountRule[];
  nodes: AlertMountNode[];
}

export interface AlertSettings {
  enabled: boolean;
  channel_ids: number[];
  created_at: ISODateString;
  updated_at: ISODateString;
}

export type AlertChannelLanguage = 'system' | 'zh' | 'en';

interface AlertChannelConfig {
  language: AlertChannelLanguage;
}

export interface TelegramBotConfig extends AlertChannelConfig {
  mode?: 'bot';
  chat_id: string;
  bot_token: string;
}

export interface TelegramMtprotoConfig extends AlertChannelConfig {
  mode: 'mtproto';
  api_id: number;
  phone: string;
  chat_id: string;
  api_hash: string;
  session?: string;
  username?: string;
}

export interface EmailConfig extends AlertChannelConfig {
  smtp_host: string;
  smtp_port: number;
  username: string;
  password: string;
  from: string;
  to: string[];
  use_tls: boolean;
}

export interface WebhookConfig extends AlertChannelConfig {
  url: string;
  secret?: string;
}

interface TelegramBotViewConfig extends AlertChannelConfig {
  mode?: 'bot';
  chat_id: string;
}

interface TelegramMtprotoViewConfig extends AlertChannelConfig {
  mode: 'mtproto';
  api_id: number;
  phone: string;
  chat_id: string;
  username?: string;
}

interface EmailViewConfig extends AlertChannelConfig {
  smtp_host: string;
  smtp_port: number;
  username: string;
  from: string;
  to: string[];
  use_tls: boolean;
}

interface WebhookViewConfig extends AlertChannelConfig {
  url: string;
}

interface AlertChannelBase {
  id: number;
  name: string;
  enabled: boolean;
  delivery_status: AlertChannelDeliveryStatus;
  last_success_at: ISODateString | null;
  last_failure_at: ISODateString | null;
  consecutive_failures: number;
  last_error_code: string | null;
  last_error: string | null;
  next_retry_at: ISODateString | null;
  next_probe_at: ISODateString | null;
  pending_count: number;
  blocked_count: number;
  created_at: ISODateString;
  updated_at: ISODateString;
}

interface TelegramAlertChannel extends AlertChannelBase {
  type: 'telegram';
  config: TelegramBotViewConfig | TelegramMtprotoViewConfig;
}

interface EmailAlertChannel extends AlertChannelBase {
  type: 'email';
  config: EmailViewConfig;
}

interface WebhookAlertChannel extends AlertChannelBase {
  type: 'webhook';
  config: WebhookViewConfig;
}

interface InvalidAlertChannel extends AlertChannelBase {
  type: AlertChannelType;
  config: null;
}

export type ValidAlertChannel = TelegramAlertChannel | EmailAlertChannel | WebhookAlertChannel;

export type AlertChannel = ValidAlertChannel | InvalidAlertChannel;

export interface AlertEvent {
  id: number;
  rule_id: number;
  rule_generation: number;
  server_id: number;
  server_name: string;
  server_hostname: string;
  server_ip?: string | null;
  status: AlertEventStatus;
  metric: string;
  rule_name: string;
  first_trigger_at: ISODateString;
  last_trigger_at: ISODateString;
  closed_at?: ISODateString | null;
  current_value?: number | null;
  effective_threshold?: number | null;
  close_reason?: string | null;
  title?: string | null;
  message?: string | null;
}

export interface AlertEventList {
  items: AlertEvent[];
  next_cursor: string | null;
  has_more: boolean;
}

export interface AlertEventSummary {
  server_id: number;
  open_count: number;
  last_trigger_at: ISODateString;
  metric: string;
  rule_name: string;
  metrics?: string[];
}

export interface AlertEventSummaryList {
  items: AlertEventSummary[];
}

export interface AlertEventServer {
  id: number;
  name: string;
}

export interface AlertEventServerList {
  items: AlertEventServer[];
}
