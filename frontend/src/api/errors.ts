export class ApiError extends Error {
    status: number
    kode: string
    detail?: Record<string, unknown>

    constructor(status: number, kode: string, pesan: string, detail?: Record<string, unknown>) {
        super(pesan)
        this.name = 'ApiError'
        this.status = status
        this.kode = kode
        this.detail = detail
    }
}