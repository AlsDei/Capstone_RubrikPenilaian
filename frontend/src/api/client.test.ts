import { afterEach, describe, expect, it, vi } from 'vitest'
import { http, HttpResponse } from 'msw'
import { apiBlob } from './client'
import { server } from '../mocks/server'
import { loginSebagaiDosen } from '../test/helpers'

describe('apiBlob', () => {
    let originalCreateObjectURL: PropertyDescriptor | undefined
    let originalRevokeObjectURL: PropertyDescriptor | undefined

    afterEach(() => {
        vi.restoreAllMocks()
        if (originalCreateObjectURL) Object.defineProperty(URL, 'createObjectURL', originalCreateObjectURL)
        else Reflect.deleteProperty(URL, 'createObjectURL')
        if (originalRevokeObjectURL) Object.defineProperty(URL, 'revokeObjectURL', originalRevokeObjectURL)
        else Reflect.deleteProperty(URL, 'revokeObjectURL')
    })

    it('mengirim token dan mengunduh blob memakai nama dari Content-Disposition', async () => {
        let authorization = ''
        server.use(
            http.get('*/api/v1/rekap', ({ request }) => {
                authorization = request.headers.get('Authorization') ?? ''
                return new HttpResponse('rekap csv', {
                    headers: {
                        'Content-Type': 'text/csv',
                        'Content-Disposition': 'attachment; filename="rekap.csv"',
                    },
                })
            }),
        )
        loginSebagaiDosen()

        const createObjectURL = vi.fn(() => 'blob:rekap')
        const revokeObjectURL = vi.fn()
        originalCreateObjectURL = Object.getOwnPropertyDescriptor(URL, 'createObjectURL')
        originalRevokeObjectURL = Object.getOwnPropertyDescriptor(URL, 'revokeObjectURL')
        Object.defineProperty(URL, 'createObjectURL', { configurable: true, value: createObjectURL })
        Object.defineProperty(URL, 'revokeObjectURL', { configurable: true, value: revokeObjectURL })
        const click = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(function (this: HTMLAnchorElement) {
            expect(this.download).toBe('rekap.csv')
            expect(this.href).toBe('blob:rekap')
        })

        await apiBlob('/rekap?format=csv')

        expect(authorization).toBe('Bearer token-uji')
        expect(createObjectURL).toHaveBeenCalledWith(expect.any(Blob))
        expect(click).toHaveBeenCalledOnce()
        await new Promise((resolve) => window.setTimeout(resolve, 1))
        expect(revokeObjectURL).toHaveBeenCalledWith('blob:rekap')
    })
})
