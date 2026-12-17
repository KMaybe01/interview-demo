import { onCLS, onFCP, onINP, onLCP, onTTFB } from 'web-vitals';
import { http } from './fetchClient.ts';
import { getAccessToken } from './token.ts';
import { initVitalsSnapshotObserver, updateVitalsSnapshot } from './vitalsSnapshot.ts';

const BATCH_INTERVAL = 3000;

interface VitalReport {
  metric: string;
  value: number;
  rating: string;
  url: string;
  version: string;
}

const reportBuffer: VitalReport[] = [];
let flushTimer: ReturnType<typeof setTimeout> | null = null;

function flushReports(): void {
  if (reportBuffer.length === 0) {
    return;
  }
  const batch = reportBuffer.splice(0);
  // 未登录（如仍停留在 /login）时不发送，避免无意义的 401
  if (getAccessToken() == null) {
    return;
  }
  http.post('/api/vitals/report', batch).catch(() => {});
}

function scheduleFlush(): void {
  if (flushTimer != null) {
    return;
  }
  flushTimer = setTimeout(() => {
    flushTimer = null;
    flushReports();
  }, BATCH_INTERVAL);
}

function getRating(value: number, metric: string): string {
  switch (metric) {
    case 'CLS': {
      return value <= 0.1 ? 'good' : value <= 0.25 ? 'needs-improvement' : 'poor';
    }
    case 'FCP':
    case 'LCP': {
      return value <= 2500 ? 'good' : value <= 4000 ? 'needs-improvement' : 'poor';
    }
    case 'TTFB': {
      return value <= 800 ? 'good' : value <= 1800 ? 'needs-improvement' : 'poor';
    }
    case 'INP': {
      return value <= 200 ? 'good' : value <= 500 ? 'needs-improvement' : 'poor';
    }
    default: {
      return 'good';
    }
  }
}

function report(name: string, value: number) {
  updateVitalsSnapshot(name, value);
  reportBuffer.push({
    metric: name,
    rating: getRating(value, name),
    url: window.location.pathname,
    value,
    version: 'web-vitals-5',
  });
  scheduleFlush();
}

export function initVitalsReporter(): void {
  initVitalsSnapshotObserver();

  // reportAllChanges keeps the snapshot fresh for page reports sent on route
  // mount, instead of waiting for page hide / first input to finalize.
  onCLS(
    (m) => {
      report(m.name, m.value);
    },
    { reportAllChanges: true },
  );
  onFCP((m) => {
    report(m.name, m.value);
  });
  onINP(
    (m) => {
      report(m.name, m.value);
    },
    { reportAllChanges: true },
  );
  onLCP(
    (m) => {
      report(m.name, m.value);
    },
    { reportAllChanges: true },
  );
  onTTFB((m) => {
    report(m.name, m.value);
  });
}
