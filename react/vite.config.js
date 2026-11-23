import { resolve } from 'node:path'
import os from 'node:os'
import { defineConfig, transformWithEsbuild } from 'vite'
import react from '@vitejs/plugin-react'

const projectRoot = resolve(import.meta.dirname)

export default defineConfig({  // Use system temp dir to reduce Windows file-lock rename failures.
  cacheDir: resolve(os.tmpdir(), 'ledger-react-vite'),
  plugins: [
    {
      name: 'js-as-jsx',
      async transform(code, id) {
        if (!id.match(/src\/.*\.js$/) || id.includes('node_modules')) {
          return null
        }
        return transformWithEsbuild(code, id, {
          loader: 'jsx',
          jsx: 'automatic',
        })
      },
    },
    react(),
  ],
  envPrefix: ['VITE_', 'REACT_APP_'],
  server: {
    host: '127.0.0.1',
    port: 5175,
    strictPort: true,
    proxy: {
      '/v1': {
        target: 'http://127.0.0.1:9693',
        changeOrigin: true,
      },
    },
  },
  resolve: {
    alias: {
      'react-spring/web.cjs': 'react-spring',
      moment: resolve(projectRoot, 'node_modules/moment/moment.js'),
    },
    dedupe: ['react', 'react-dom', '@emotion/react', '@emotion/styled', 'moment'],
  },
  optimizeDeps: {
    include: ['moment', 'moment-jalaali', 'jalaali-js'],
    needsInterop: ['moment-jalaali'],
    esbuildOptions: {
      loader: {
        '.js': 'jsx',
      },
      sourcemap: false,
    },
  },
})
