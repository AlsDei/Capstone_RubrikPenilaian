import { setupWorker } from 'msw/browser'
import { handlersKoordinator, handlersPenilai } from './handlers'

export const worker = setupWorker(...handlersPenilai, ...handlersKoordinator)