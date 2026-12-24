import React from 'react';
import { useI18n } from '@i18n';
import type { AlertChannelType, AlertTelegramMode } from '@app-types/admin';
import { pushTopBanner } from '@runtime/topBannerRuntime';
import { useApiErrorHandler } from '@hooks/useApiErrorHandler';
import { ApiError } from '@lib/api';
import {
  pingAlertMtproto,
  requestAlertMtprotoCode,
  submitAlertMtprotoPassword,
  verifyAlertMtprotoCode,
} from '@lib/adminApi';
import { testAlertChannel } from '@stores/alertChannelsStore';

type ConnectionStatus = 'unknown' | 'valid' | 'invalid';
type LoginScope = {
  key: string;
  version: number;
};
type ActiveLoginScope = LoginScope & {
  isOpen: boolean;
};

type PendingLogin = 'request_code' | 'verify_code' | 'submit_password' | 'test';

type LoginState = {
  connectionStatus: ConnectionStatus;
  connectionReason: string | null;
  loginId: string | null;
  loginCode: string;
  twoFactorPassword: string;
  passwordRequired: boolean;
  pending: PendingLogin | null;
};

const initialLoginState: LoginState = {
  connectionStatus: 'unknown',
  connectionReason: null,
  loginId: null,
  loginCode: '',
  twoFactorPassword: '',
  passwordRequired: false,
  pending: null,
};

export const useTelegramMtprotoLogin = ({
  isOpen,
  channelId,
  channelType,
  telegramMode,
}: {
  isOpen: boolean;
  channelId?: number;
  channelType: AlertChannelType;
  telegramMode: AlertTelegramMode;
}) => {
  const { t } = useI18n();
  const apiError = useApiErrorHandler();
  const [state, setState] = React.useState<LoginState>(initialLoginState);
  const {
    connectionStatus,
    connectionReason,
    loginId,
    loginCode,
    twoFactorPassword,
    passwordRequired,
    pending,
  } = state;
  const scopeKey = `${isOpen ? 'open' : 'closed'}:${channelId ?? 'new'}:${channelType}:${telegramMode}`;
  const activeScopeRef = React.useRef<ActiveLoginScope>({ key: scopeKey, version: 0, isOpen });
  const pendingRef = React.useRef<PendingLogin | null>(null);

  React.useLayoutEffect(() => {
    activeScopeRef.current = {
      key: scopeKey,
      version:
        activeScopeRef.current.key === scopeKey
          ? activeScopeRef.current.version
          : activeScopeRef.current.version + 1,
      isOpen,
    };
    pendingRef.current = null;
    setState(initialLoginState);
  }, [isOpen, scopeKey]);

  const currentScope = React.useCallback((): LoginScope => {
    const { key, version } = activeScopeRef.current;
    return { key, version };
  }, []);

  const isCurrentScope = React.useCallback((scope: LoginScope): boolean => {
    const current = activeScopeRef.current;
    return current.isOpen && current.key === scope.key && current.version === scope.version;
  }, []);

  const beginPending = React.useCallback(
    (next: PendingLogin): LoginScope | null => {
      if (pendingRef.current) return null;
      pendingRef.current = next;
      setState((current) => (current.pending ? current : { ...current, pending: next }));
      return currentScope();
    },
    [currentScope],
  );

  const finishPending = React.useCallback(
    (scope: LoginScope, current: PendingLogin): void => {
      if (!isCurrentScope(scope)) return;
      if (pendingRef.current === current) pendingRef.current = null;
      setState((state) => (state.pending === current ? { ...state, pending: null } : state));
    },
    [isCurrentScope],
  );

  const requireChannelId = React.useCallback((): number | null => {
    if (!channelId) {
      pushTopBanner(t('admin_alerts_channels_need_save'), { tone: 'warning' });
      return null;
    }
    return channelId;
  }, [channelId, t]);

  const setLoginCode = React.useCallback((value: string) => {
    setState((current) => ({ ...current, loginCode: value }));
  }, []);

  const setTwoFactorPassword = React.useCallback((value: string) => {
    setState((current) => ({ ...current, twoFactorPassword: value }));
  }, []);

  const handleLoginError = React.useCallback(
    (scope: LoginScope, error: unknown, fallback: string) => {
      if (!isCurrentScope(scope)) return;
      if (loginId && error instanceof ApiError) {
        if (error.status === 400 && error.code === 'invalid_code') {
          setState((current) => ({ ...current, loginCode: '' }));
          pushTopBanner(t('admin_alerts_channels_code_invalid'), { tone: 'warning' });
          return;
        }
        if (
          pendingRef.current === 'verify_code' &&
          error.status === 503 &&
          error.code === 'notify_error'
        ) {
          pushTopBanner(fallback, { tone: 'error' });
          return;
        }
        const expired = error.status === 400 && error.code === 'code_expired';
        if (
          expired ||
          (error.status === 404 && error.code === 'not_found') ||
          (error.status === 409 && error.code === 'channel_changed')
        ) {
          setState(initialLoginState);
          const message = expired
            ? 'admin_alerts_channels_code_expired'
            : 'admin_alerts_channels_login_restart';
          pushTopBanner(t(message), { tone: 'warning' });
          return;
        }
      }
      apiError(error, fallback);
    },
    [apiError, isCurrentScope, loginId, t],
  );

  const requestCode = React.useCallback(async () => {
    const id = requireChannelId();
    if (!id) return;
    const scope = beginPending('request_code');
    if (!scope) return;
    try {
      const { login_id: nextLoginId } = await requestAlertMtprotoCode(id);
      if (!isCurrentScope(scope)) return;
      setState({ ...initialLoginState, loginId: nextLoginId });
      pushTopBanner(t('admin_alerts_channels_request_code_success'), { tone: 'info' });
    } catch (error) {
      handleLoginError(scope, error, t('admin_alerts_channels_request_code_failed'));
    } finally {
      finishPending(scope, 'request_code');
    }
  }, [beginPending, finishPending, handleLoginError, isCurrentScope, requireChannelId, t]);

  const verifyCode = React.useCallback(async () => {
    const code = loginCode.trim();
    if (!loginId || !code) return;
    const scope = beginPending('verify_code');
    if (!scope) return;
    try {
      const response = await verifyAlertMtprotoCode({
        login_id: loginId,
        code,
      });
      if (!isCurrentScope(scope)) return;
      if (response?.password_required) {
        setState((current) => ({ ...current, loginCode: '', passwordRequired: true }));
        pushTopBanner(t('admin_alerts_channels_password_required'), { tone: 'warning' });
      } else {
        setState(initialLoginState);
        pushTopBanner(t('admin_alerts_channels_verify_code_success'), { tone: 'info' });
      }
    } catch (error) {
      handleLoginError(scope, error, t('admin_alerts_channels_verify_code_failed'));
    } finally {
      finishPending(scope, 'verify_code');
    }
  }, [beginPending, finishPending, handleLoginError, isCurrentScope, loginCode, loginId, t]);

  const submitPassword = React.useCallback(async () => {
    const password = twoFactorPassword;
    if (!loginId || !password.trim()) return;
    const scope = beginPending('submit_password');
    if (!scope) return;
    try {
      await submitAlertMtprotoPassword({
        login_id: loginId,
        password,
      });
      if (!isCurrentScope(scope)) return;
      setState(initialLoginState);
      pushTopBanner(t('admin_alerts_channels_password_submit_success'), { tone: 'info' });
    } catch (error) {
      handleLoginError(scope, error, t('admin_alerts_channels_password_submit_failed'));
    } finally {
      finishPending(scope, 'submit_password');
    }
  }, [
    beginPending,
    finishPending,
    handleLoginError,
    isCurrentScope,
    loginId,
    t,
    twoFactorPassword,
  ]);

  const testConnection = React.useCallback(async () => {
    const id = requireChannelId();
    if (!id) return;
    const scope = beginPending('test');
    if (!scope) return;
    try {
      if (channelType === 'telegram' && telegramMode === 'mtproto') {
        const result = await pingAlertMtproto(id);
        if (!isCurrentScope(scope)) return;
        setState((current) => ({
          ...current,
          connectionStatus: result.valid ? 'valid' : 'invalid',
          connectionReason: result.valid ? null : (result.reason ?? null),
        }));
        if (result.valid) {
          pushTopBanner(t('admin_alerts_channels_test_success'), { tone: 'info' });
        } else {
          pushTopBanner(t('admin_alerts_channels_test_failed'), { tone: 'error' });
        }
      } else {
        const didTest = await testAlertChannel(id);
        if (!isCurrentScope(scope)) return;
        if (!didTest) return;
        pushTopBanner(t('admin_alerts_channels_test_success'), { tone: 'info' });
      }
    } catch (error) {
      handleLoginError(scope, error, t('admin_alerts_channels_test_failed'));
    } finally {
      finishPending(scope, 'test');
    }
  }, [
    beginPending,
    channelType,
    finishPending,
    handleLoginError,
    isCurrentScope,
    requireChannelId,
    t,
    telegramMode,
  ]);

  const connectionLabel =
    connectionStatus === 'valid'
      ? t('admin_alerts_channels_status_valid')
      : connectionStatus === 'invalid'
        ? t('admin_alerts_channels_status_invalid')
        : t('admin_alerts_channels_status_unknown');
  const connectionClass =
    connectionStatus === 'valid'
      ? 'text-(--theme-fg-success-strong) dark:text-(--theme-fg-success-muted)'
      : connectionStatus === 'invalid'
        ? 'text-(--theme-fg-danger) dark:text-(--theme-fg-danger)'
        : 'text-(--theme-fg-warning) dark:text-(--theme-fg-warning)';
  const connectionDotClass =
    connectionStatus === 'valid'
      ? 'bg-(--theme-fg-success-soft) shadow-[0_0_6px] shadow-(color:--theme-fg-success-soft)/40'
      : connectionStatus === 'invalid'
        ? 'bg-(--theme-fg-danger-soft) shadow-[0_0_6px] shadow-(color:--theme-border-underline-nav-active)/40'
        : 'bg-(--theme-fg-warning) shadow-[0_0_6px] shadow-(color:--theme-fg-warning)/60';

  return {
    loginCode,
    setLoginCode,
    twoFactorPassword,
    setTwoFactorPassword,
    canEnterCode: !!loginId && !passwordRequired && !pending,
    canEnterPassword: passwordRequired && !pending,
    isPending: pending !== null,
    connectionStatus,
    connectionReason,
    connectionLabel,
    connectionClass,
    connectionDotClass,
    requestCode,
    verifyCode,
    submitPassword,
    testConnection,
  };
};

export type TelegramMtprotoLoginState = ReturnType<typeof useTelegramMtprotoLogin>;
