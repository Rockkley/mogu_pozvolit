export type ToastState = { message: string; tone: 'ok' | 'err' } | null;

interface ToastProps {
    toast: ToastState;
}

export function Toast({ toast }: ToastProps) {
    return <div className={`toast ${toast ? `show ${toast.tone}` : ''}`}>{toast?.message}</div>;
}
