import { useEffect, useRef } from 'react';
import { useLocation } from 'react-router';
import { routes } from '../routes';
import { http } from '../utils/fetchClient.ts';
import { getAccessToken } from '../utils/token.ts';
import { getVitalsSnapshot } from '../utils/vitalsSnapshot.ts';

function getPageName(pathname: string): string {
  const r = routes.find((r) => r.path === pathname);
  return r?.name ?? pathname;
}

const navigationTimings: ReadonlyMap<string, number> = (() => {
  const timings = new Map<string, number>();
  if (typeof performance.getEntriesByType === 'function') {
    const navEntries = performance.getEntriesByType('navigation');
    if (navEntries.length > 0) {
      const nav = navEntries[0];
      timings.set('domContentLoaded', nav.domContentLoadedEventEnd - nav.startTime);
      timings.set('domComplete', nav.domComplete - nav.startTime);
      timings.set('load', nav.loadEventEnd - nav.startTime);
    }
  }
  return timings;
})();

export default function PageTracker({ children }: { children: React.ReactNode }) {
  const location = useLocation();
  const { pathname } = location;
  const renderStartRef = useRef(performance.now());
  const reportedRef = useRef(false);
  const prevPathRef = useRef(pathname);
  const referrerRef = useRef('');

  if (prevPathRef.current !== pathname) {
    referrerRef.current = prevPathRef.current;
    prevPathRef.current = pathname;
    reportedRef.current = false;
    renderStartRef.current = performance.now();
  }

  useEffect(() => {
    // Keep the guard inside the callback: under StrictMode React runs
    // setup -> cleanup -> setup, so flipping reportedRef during setup would
    // cancel the only timer and suppress every page report in development.
    const timer = setTimeout(() => {
      if (reportedRef.current) {
        return;
      }
      reportedRef.current = true;

      if (pathname === '/login' || getAccessToken() == null) {
        return;
      }
      const renderEnd = performance.now();
      const renderDuration = renderEnd - renderStartRef.current;
      const pageName = getPageName(pathname);

      const v = getVitalsSnapshot();
      http
        .post('/api/vitals/page-report', [
          {
            cls: v.CLS,
            inp: v.INP,
            lcp: v.LCP,
            pageName,
            path: pathname,
            referrer: referrerRef.current,
            renderDuration: Math.round(renderDuration * 100) / 100,
          },
        ])
        // eslint-disable-next-line no-console -- log API errors for debugging
        .catch((error) => console.warn('[PageTracker] page-report failed', error));

      if (navigationTimings.size > 0 && pathname !== '/login') {
        http
          .post(
            '/api/vitals/report',
            [...navigationTimings.entries()].map(([metric, value]) => ({
              metric,
              rating: 'good',
              url: pathname,
              value: Math.round(value * 100) / 100,
              version: 'navigation',
            })),
          )
          // eslint-disable-next-line no-console -- log API errors for debugging
          .catch((error) => console.warn('[PageTracker] vitals/report failed', error));
      }
    }, 0);

    return () => clearTimeout(timer);
  }, [pathname]);

  return children;
}
