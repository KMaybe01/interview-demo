import react from '@vitejs/plugin-react';
import { fileURLToPath } from 'node:url';
import { visualizer } from 'rollup-plugin-visualizer';
import { defineConfig } from 'vitest/config';

const base = process.env.VITE_BASE_PATH || '/';
const isAnalyze = process.env.ANALYZE === 'true';
const packagesDir = fileURLToPath(new URL('../../packages/', import.meta.url));

export default defineConfig({
  plugins: [
    react(),
    ...(isAnalyze
      ? [
          visualizer({
            emitFile: true,
            filename: 'stats.html',
            open: true,
          }),
        ]
      : []),
  ],
  resolve: {
    // Windows 下 bun 创建的 workspace 符号链接可能被标记为不可信，Node/Vite 无法穿越；
    // 直接映射到源码，彻底摆脱对 node_modules 链接形态的依赖。
    alias: [
      {
        find: /^@interview-demo\/(shared-[^/]+)$/,
        replacement: `${packagesDir}$1/src/index.ts`,
      },
      {
        find: /^@interview-demo\/(shared-[^/]+)\/(.+)$/,
        replacement: `${packagesDir}$1/src/$2.ts`,
      },
    ],
  },
  base,
  server: {
    port: 5000,
    host: 'localhost',
    fs: {
      allow: ['../../../..'],
    },
  },
  build: {
    sourcemap: false,
    cssCodeSplit: true,
    cssMinify: true,
    target: 'es2020',
    modulePreload: {
      polyfill: false,
    },
    chunkSizeWarningLimit: 400,
    rolldownOptions: {
      output: {
        entryFileNames: 'assets/[name]-[hash].js',
        chunkFileNames: 'assets/[name]-[hash].js',
        assetFileNames: 'assets/[name]-[hash][extname]',
        codeSplitting: {
          groups: [
            {
              name: 'vendor-react',
              test: /node_modules[/\\](react|react-dom|react-router|zustand|scheduler)/,
              priority: 30,
            },
            {
              name: 'antd',
              test: /node_modules[/\\]antd[/\\]/,
              priority: 25,
            },
            {
              name: 'antd-icons',
              test: /node_modules[/\\]@ant-design[/\\]icons/,
              priority: 26,
            },
            {
              name: 'antd-cssinjs',
              test: /node_modules[/\\]@ant-design[/\\]cssinjs/,
              priority: 26,
            },
            {
              name: 'dayjs',
              test: /node_modules[/\\]dayjs/,
              priority: 24,
            },
            {
              name: 'motion',
              test: /node_modules[/\\](motion|framer-motion)/,
              priority: 27,
            },
          ],
        },
      },
    },
  },
  test: {
    globals: true,
    environment: 'jsdom',
    setupFiles: './src/test-setup.ts',
    css: { modules: { classNameStrategy: 'non-scoped' } },
    // 限制 worker 数，避免 monorepo 并行测试时因 jsdom/mermaid 内存占用触发 OOM
    maxWorkers: 2,
  },
});
