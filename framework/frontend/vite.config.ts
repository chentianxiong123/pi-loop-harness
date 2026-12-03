import { defineConfig, loadEnv } from 'vite'
import react from '@vitejs/plugin-react'

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, '.', 'FRAMEWORK_')

  return {
    plugins: [react()],
    build: {
      outDir: '../infra/web/public/build',
      emptyOutDir: true,
    },
    server: {
      port: Number(env.FRAMEWORK_DEV_PORT || 5173),
      strictPort: true,
      proxy: {
        '/api': env.FRAMEWORK_API_TARGET || 'http://localhost:8100',
      },
    },
  }
})
