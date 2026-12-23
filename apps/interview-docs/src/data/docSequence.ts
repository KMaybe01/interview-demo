import { getAllDocUrls } from './docUrls';
import { type NavItem, navConfig } from './navigation';

export interface DocRef {
  url: string;
  title: string;
}

const NUMBER_PREFIX_RE =
  /^(?:\d+|阶段\d+(?:-\d+)?|第[一二三四五六七八九十百千\d]+[章讲部节])[-—、.\s]*/;

const collator = new Intl.Collator('zh', { numeric: true, sensitivity: 'base' });

/** 统一去掉尾部斜杠，与 loadContent / docUrls 的 URL 形态一致 */
const normalizeUrl = (url: string): string => (url === '/' ? '/' : url.replace(/\/+$/, ''));

const allDocUrls = new Set(getAllDocUrls());
/** 侧边栏导航中 link → text 的标题映射（link 去尾部斜杠，首页 `/` 排除） */
const navTitles = new Map<string, string>();
/** 侧边栏导航的 DFS 顺序，即上下篇阅读顺序 */
const navUrls: string[] = [];
const seenNavUrls = new Set<string>();

function collectNavEntries(items: NavItem[]): void {
  for (const item of items) {
    if (item.link) {
      const url = normalizeUrl(item.link);
      if (url !== '/' && !navTitles.has(url)) {
        navTitles.set(url, item.text);
      }
      if (url !== '/' && allDocUrls.has(url) && !seenNavUrls.has(url)) {
        seenNavUrls.add(url);
        navUrls.push(url);
      }
    }
    if (item.items) {
      collectNavEntries(item.items);
    }
  }
}

collectNavEntries(navConfig);

/**
 * 按 URL 路径段做数字感知的中文自然排序，仅用于导航未收录文档的兜底排列。
 */
function compareDocUrls(a: string, b: string): number {
  const pa = a.split('/').filter(Boolean);
  const pb = b.split('/').filter(Boolean);
  const len = Math.min(pa.length, pb.length);
  for (let i = 0; i < len; i++) {
    const result = collator.compare(pa[i], pb[i]);
    if (result !== 0) return result;
  }
  return pa.length - pb.length;
}

/** 全部文档的有序阅读序列：与侧边栏 `navConfig` 顺序一致 */
export const sortedDocUrls: string[] = [...navUrls];
// 导航未收录的文档（如目录 index 概览页）放在同目录首个导航条目前，其余按自然序追加末尾
const unlistedUrls = [...allDocUrls].filter((url) => !seenNavUrls.has(url)).sort(compareDocUrls);
for (const url of unlistedUrls) {
  const insertAt = sortedDocUrls.findIndex((listed) => listed.startsWith(`${url}/`));
  if (insertAt >= 0) {
    sortedDocUrls.splice(insertAt, 0, url);
  } else {
    sortedDocUrls.push(url);
  }
}

function titleFromSegment(segment: string): string {
  const stripped = segment.replace(NUMBER_PREFIX_RE, '').trim();
  return stripped || segment;
}

function toDocRef(url: string): DocRef {
  const lastSegment = url.split('/').filter(Boolean).pop() ?? url;
  return { url, title: navTitles.get(url) ?? titleFromSegment(lastSegment) };
}

export function getAdjacentDocs(url: string): { prev: DocRef | null; next: DocRef | null } {
  const idx = sortedDocUrls.indexOf(url);
  if (idx < 0) return { prev: null, next: null };
  return {
    prev: idx > 0 ? toDocRef(sortedDocUrls[idx - 1]) : null,
    next: idx < sortedDocUrls.length - 1 ? toDocRef(sortedDocUrls[idx + 1]) : null,
  };
}
