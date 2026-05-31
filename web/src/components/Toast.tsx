export type ToastState = { message: string; tone: 'ok' | 'err' } | null;

interface ToastProps {
    toast: ToastState;
}

/**
 * role="status" + aria-live="polite" ensures screen readers announce toast messages
 * without interrupting ongoing speech. aria-atomic prevents partial reads.
 */
export function Toast({ toast }: ToastProps) {
    return (
        <div
            role="status"
            aria-live="polite"
            aria-atomic="true"
            className={`toast ${toast ? `show ${toast.tone}` : ''}`}
        >
            {toast?.message}
        </div>
    );
}