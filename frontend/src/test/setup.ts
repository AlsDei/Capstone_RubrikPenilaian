import '@testing-library/jest-dom/vitest'
import { afterAll, afterEach, beforeAll } from 'vitest'
import { cleanup } from '@testing-library/react'
import { server } from '../mocks/server'
import { mockDb } from '../mocks/handlers'
import { useSession } from '../store/session'

beforeAll(() => server.listen())
afterEach(() => {
    cleanup()
    server.resetHandlers()
    mockDb.reset()
    sessionStorage.clear()
    useSession.getState().logout()
})
afterAll(() => server.close())