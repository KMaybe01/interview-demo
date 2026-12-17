import { defineConfig } from 'vitest/config';
import react from '@vitejs/plugin-react';
import { fileURLToPath } from 'node:url';
import { visualizer } from 'rollup-plugin-visualizer';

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
  optimizeDeps: {
    include: ['react-is', 'is-mobile', '@rc-component/cascader'],
  },
  server: {
    port: 5175,
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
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
              test: /node_modules[\/\\](react|react-dom|react-is|react-router|scheduler|zustand)[\/\\]/,
              priority: 30,
            },
            {
              name: 'vendor-antd-x',
              test: /node_modules[\/\\]@ant-design[\/\\](x|x-sdk)[\/\\]/,
              priority: 28,
            },
            {
              name: 'vendor-antd-x-markdown',
              test: /node_modules[\/\\]@ant-design[\/\\]x-markdown[\/\\]/,
              priority: 29,
            },
            {
              name: 'vendor-antd-x-card',
              test: /node_modules[\/\\]@ant-design[\/\\]x-card[\/\\]/,
              priority: 29,
            },
            {
              name: 'vendor-a2ui',
              test: /node_modules[\/\\]@a2ui[\/\\]/,
              priority: 28,
            },
            {
              name: 'vendor-motion',
              test: /node_modules[\/\\](motion|framer-motion)[\/\\]/,
              priority: 27,
            },
            {
              name: 'vendor-antd-icons',
              test: /node_modules[\/\\]@ant-design[\/\\]icons[\/\\]/,
              priority: 26,
            },
            {
              name: 'vendor-antd-cssinjs',
              test: /node_modules[\/\\]@ant-design[\/\\]cssinjs[\/\\]/,
              priority: 26,
            },
            {
              name: 'vendor-antd',
              test: /node_modules[\/\\]antd[\/\\]/,
              priority: 25,
            },
            {
              name: 'vendor',
              test: /node_modules[\/\\]/,
              priority: 0,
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
  },
});
