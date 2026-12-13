import { useEffect, useRef, type RefObject } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import type { ApiError } from '../api/errors'

const skema = z.object({
    alasan: z.string().trim().min(10, 'Alasan minimal 10 karakter.').max(500, 'Alasan maksimal 500 karakter.'),
})
type FormValues = z.infer<typeof skema>

interface AlasanDialogProps {
    terbuka: boolean
    sedang: boolean
    pemicuRef: RefObject<HTMLButtonElement | null>
    pesanGalat?: string | null
    onRetry?: () => void
    onClose: () => void
    onConfirm: (alasan: string) => Promise<ApiError | null>
}

export default function AlasanDialog({
    terbuka, sedang, pemicuRef, pesanGalat, onRetry, onClose, onConfirm,
}: AlasanDialogProps) {
    const textareaRef = useRef<HTMLTextAreaElement>(null)
    const {
        register, handleSubmit, setError,
        formState: { errors },
    } = useForm<FormValues>({
        resolver: zodResolver(skema),
        defaultValues: { alasan: '' },
    })

    useEffect(() => {
        if (!terbuka) return
        textareaRef.current?.focus()
        const pemicu = pemicuRef.current
        return () => pemicu?.focus()
    }, [pemicuRef, terbuka])

    if (!terbuka) return null

    const alasanField = register('alasan')

    async function kirim({ alasan }: FormValues) {
        const error = await onConfirm(alasan)
        if (!error) {
            onClose()
            return
        }
        if (error.status === 422) {
            const detail = error.detail?.alasan
            setError('alasan', {
                type: 'server',
                message: typeof detail === 'string' ? detail : error.message,
            })
        }
    }

    return (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4">
            <section
                role="dialog"
                aria-modal="true"
                aria-labelledby="alasan-dialog-title"
                className="w-full max-w-lg rounded-lg bg-white p-5 shadow-xl"
                onKeyDown={(event) => {
                    if (event.key === 'Escape') {
                        event.preventDefault()
                        if (!sedang) onClose()
                    }
                }}
            >
                <h2 id="alasan-dialog-title" className="text-lg font-semibold">Buka kembali komponen</h2>
                <p className="mt-1 text-sm text-gray-700">Masukkan alasan 10–500 karakter.</p>
                {pesanGalat && (
                    <p role="alert" className="mt-3 rounded-lg border border-red-300 bg-red-50 p-2 text-sm text-red-900">
                        {pesanGalat}
                    </p>
                )}
                <form noValidate className="mt-4 space-y-3" onSubmit={handleSubmit(kirim)}>
                    <div>
                        <label htmlFor="alasan-buka-kembali" className="block text-sm font-medium">Alasan</label>
                        <textarea
                            {...alasanField}
                            ref={(element) => {
                                alasanField.ref(element)
                                textareaRef.current = element
                            }}
                            id="alasan-buka-kembali"
                            rows={4}
                            aria-invalid={!!errors.alasan}
                            aria-describedby={errors.alasan ? 'alasan-error' : undefined}
                            className="mt-1 w-full rounded-lg border px-3 py-2"
                        />
                        {errors.alasan && (
                            <p id="alasan-error" role="alert" className="mt-1 text-sm text-red-700">
                                {errors.alasan.message}
                            </p>
                        )}
                    </div>
                    <div className="flex justify-end gap-2">
                        {onRetry && (
                            <button type="button" disabled={sedang} onClick={onRetry} className="rounded-lg border px-3 py-2 disabled:opacity-50">
                                Coba lagi
                            </button>
                        )}
                        <button type="button" disabled={sedang} onClick={onClose} className="rounded-lg border px-3 py-2 disabled:opacity-50">
                            Batal
                        </button>
                        <button type="submit" disabled={sedang} className="rounded-lg bg-blue-700 px-3 py-2 text-white disabled:opacity-50">
                            {sedang ? 'Memproses…' : 'Buka kembali'}
                        </button>
                    </div>
                </form>
            </section>
        </div>
    )
}
