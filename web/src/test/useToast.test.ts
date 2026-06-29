import { describe, it, expect, vi } from 'vitest';
import { renderHook, act } from '@testing-library/react';
import { useToast } from '../hooks/useToast';

describe('useToast', () => {
    it('initial state: toast is null', () => {
        const { result } = renderHook(() => useToast());
        expect(result.current.toast).toBeNull();
    });

    it('showMessage sets toast state', () => {
        const { result } = renderHook(() => useToast());
        act(() => {
            result.current.showMessage('Запись добавлена', 'ok');
        });
        expect(result.current.toast).toEqual({ message: 'Запись добавлена', tone: 'ok' });
    });

    it('showMessage with err tone', () => {
        const { result } = renderHook(() => useToast());
        act(() => {
            result.current.showMessage('Ошибка', 'err');
        });
        expect(result.current.toast?.tone).toBe('err');
    });

    it('toast auto-clears after 2600ms', async () => {
        vi.useFakeTimers();
        const { result } = renderHook(() => useToast());
        act(() => {
            result.current.showMessage('Msg', 'ok');
        });
        expect(result.current.toast).not.toBeNull();
        act(() => { vi.advanceTimersByTime(2600); });
        expect(result.current.toast).toBeNull();
        vi.useRealTimers();
    });

    it('subsequent showMessage resets the timer', () => {
        vi.useFakeTimers();
        const { result } = renderHook(() => useToast());
        act(() => { result.current.showMessage('First', 'ok'); });
        act(() => { vi.advanceTimersByTime(1000); });
        act(() => { result.current.showMessage('Second', 'err'); });
        act(() => { vi.advanceTimersByTime(1000); });
        expect(result.current.toast?.message).toBe('Second');
        act(() => { vi.advanceTimersByTime(1600); });
        expect(result.current.toast).toBeNull();
        vi.useRealTimers();
    });
});