import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { RouterProvider } from 'react-router-dom'
import { router } from './router'
import './index.css'

async function mulai() {
  // Hanya di dev dan hanya bila diminta; tidak pernah ikut ke build produksi.
  if (import.meta.env.DEV && import.meta.env.VITE_USE_MOCK === 'true') {
    const { worker } = await import('./mocks/browser')
    await worker.start(
      { onUnhandledRequest: 'bypass' } as Parameters<typeof worker.start>[0] & {
        onUnhandledRequest: 'bypass'
      },
    ) // login dll. lolos ke backend asli
  }
  createRoot(document.getElementById('root')!).render(
    <StrictMode>
      <RouterProvider router={router} />
    </StrictMode>,
  )
}
void mulai()