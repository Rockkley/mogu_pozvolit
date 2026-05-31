import { useCallback, useState } from 'react';
import type { ToastState } from '../components/Toast';

const TOAST_DURATION_MS = 2600;

export function useToast() {
    const [toast, setToast] = useState<ToastState>(null);

    const showMessage = useCallback((message: string, tone: 'ok' | 'err') => {
        setToast({ message, tone });
        window.setTimeout(() => setToast(null), TOAST_DURATION_MS);
    }, []);

    return { toast, showMessage };
}