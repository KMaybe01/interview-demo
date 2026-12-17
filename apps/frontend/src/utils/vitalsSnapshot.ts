export interface VitalsSnapshot {
  LCP: number;
  INP: number;
  CLS: number;
}

const snapshot: VitalsSnapshot = {
  LCP: 0,
  INP: 0,
  CLS: 0,
};

export function updateVitalsSnapshot(metric: string, value: number): void {
  if (metric === 'LCP' || metric === 'INP' || metric === 'CLS') {
    (snapshot as unknown as Record<string, number>)[metric] = value;
  }
}

export function getVitalsSnapshot(): VitalsSnapshot {
  return { ...snapshot };
}

type LayoutShiftEntry = PerformanceEntry & { hadRecentInput?: boolean; value?: number };
type EventTimingEntry = PerformanceEntry & { duration: number };

let observerStarted = false;
let clsTotal = 0;

/**
 * web-vitals finalizes LCP/INP/CLS only on page hide or after user input, and
 * drops them entirely when the tab was loaded in the background. Page reports
 * are sent on route mount, so read the raw performance entries as a fallback.
 */
export function initVitalsSnapshotObserver(): void {
  if (observerStarted || typeof PerformanceObserver === 'undefined') {
    return;
  }
  observerStarted = true;

  const observe = (type: string, handler: (entries: PerformanceEntry[]) => void): void => {
    try {
      const observer = new PerformanceObserver((list) => handler(list.getEntries()));
      observer.observe({ type, buffered: true });
    } catch {
      // Entry type is not supported by this browser.
    }
  };

  observe('largest-contentful-paint', (entries) => {
    // Ignore candidates created long after navigation: SPA re-renders keep
    // producing LCP entries that are not page-load metrics.
    for (const entry of entries) {
      if (entry.startTime <= 30_000 && entry.startTime > snapshot.LCP) {
        snapshot.LCP = Math.round(entry.startTime * 100) / 100;
      }
    }
  });

  observe('layout-shift', (entries) => {
    for (const entry of entries as LayoutShiftEntry[]) {
      if (!entry.hadRecentInput) {
        clsTotal += entry.value ?? 0;
      }
    }
    snapshot.CLS = Math.round(clsTotal * 1000) / 1000;
  });

  observe('event', (entries) => {
    for (const entry of entries as EventTimingEntry[]) {
      if (entry.duration > snapshot.INP) {
        snapshot.INP = Math.round(entry.duration * 100) / 100;
      }
    }
  });
}
