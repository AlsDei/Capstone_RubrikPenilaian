import { setupWorker } from 'msw/browser'
import { handlersPenilai } from './handlers'

export const worker = setupWorker(...handlersPenilai)