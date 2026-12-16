const ACCESS_TOKEN_KEY = 'access_token';
const REFRESH_TOKEN_KEY = 'refresh_token';

/** 登录态变化事件（登录成功 / 刷新失败 / 主动退出） */
export const AUTH_EVENT = 'ai-demo:auth-changed';

export function getAccessToken(): string | null {
  return localStorage.getItem(ACCESS_TOKEN_KEY);
}

export function getRefreshToken(): string | null {
  return localStorage.getItem(REFRESH_TOKEN_KEY);
}

export function setTokens(access: string, refresh: string): void {
  localStorage.setItem(ACCESS_TOKEN_KEY, access);
  localStorage.setItem(REFRESH_TOKEN_KEY, refresh);
}

export function clearTokens(): void {
  localStorage.removeItem(ACCESS_TOKEN_KEY);
  localStorage.removeItem(REFRESH_TOKEN_KEY);
  window.dispatchEvent(new Event(AUTH_EVENT));
}

export function parseToken(token: string): { sub: string; exp: number; role: string } | null {
  try {
    const payload = JSON.parse(atob(token.split('.')[1])) as {
      sub: string;
      exp: number;
      role: string;
    };
    return { exp: payload.exp, role: payload.role, sub: payload.sub };
  } catch {
    return null;
  }
}

export function isTokenExpired(token: string, bufferMs = 30_000): boolean {
  const payload = parseToken(token);
  return payload == null || payload.exp * 1000 < Date.now() + bufferMs;
}

export function isAuthenticated(): boolean {
  const token = getAccessToken();
  if (token == null) {
    return false;
  }
  if (!isTokenExpired(token)) {
    return true;
  }
  return getRefreshToken() != null;
}

async function doRefresh(): Promise<string | null> {
  const refresh = getRefreshToken();
  if (refresh == null) {
    return null;
  }
  try {
    const res = await fetch('/api/auth/refresh', {
      body: JSON.stringify({ refresh_token: refresh }),
      headers: { 'Content-Type': 'application/json' },
      method: 'POST',
    });
    if (!res.ok) {
      clearTokens();
      return null;
    }
    const data = (await res.json()) as { access_token: string; refresh_token: string };
    setTokens(data.access_token, data.refresh_token);
    return data.access_token;
  } catch {
    return null;
  }
}

let refreshPromise: Promise<string | null> | null = null;

function refreshAccessToken(): Promise<string | null> {
  refreshPromise ??= doRefresh().finally(() => {
    refreshPromise = null;
  });
  return refreshPromise;
}

export async function login(username: string, password: string): Promise<void> {
  const res = await fetch('/api/auth/login', {
    body: JSON.stringify({ password, username }),
    headers: { 'Content-Type': 'application/json' },
    method: 'POST',
  });
  if (!res.ok) {
    const data = (await res.json().catch(() => null)) as { error?: string } | null;
    throw new Error(data?.error ?? `登录失败（HTTP ${res.status}）`);
  }
  const data = (await res.json()) as { access_token: string; refresh_token: string };
  setTokens(data.access_token, data.refresh_token);
  window.dispatchEvent(new Event(AUTH_EVENT));
}

/**
 * 自动附加 Bearer Token 的 fetch：
 * - token 即将过期时先用 refresh_token 轮换
 * - 仍返回 401 时刷新并重试一次，刷新失败则清空登录态
 */
export async function authFetch(url: string, init: RequestInit = {}): Promise<Response> {
  let token = getAccessToken();
  if (token != null && isTokenExpired(token)) {
    token = await refreshAccessToken();
  }

  const withAuth = (bearer: string | null): RequestInit => {
    const headers = new Headers(init.headers);
    if (bearer != null) {
      headers.set('Authorization', `Bearer ${bearer}`);
    }
    return { ...init, headers };
  };

  let response = await fetch(url, withAuth(token));
  if (response.status === 401) {
    const newToken = await refreshAccessToken();
    if (newToken != null) {
      response = await fetch(url, withAuth(newToken));
    } else if (token != null) {
      clearTokens();
    }
  }
  return response;
}
