import { useState, useCallback } from 'react';
import type { CalculateResult } from '../../../types/api';
import type { CalculatorFilters } from '../types';

interface UseCalculatorWishParams {
    data: CalculateResult | null;
    setFilters: React.Dispatch<React.SetStateAction<CalculatorFilters>>;
}

export function useCalculatorWish({ data, setFilters }: UseCalculatorWishParams) {
    const [index, setIndex] = useState(0);
    const [direction, setDirection] = useState<'left' | 'right'>('right');
    const [updating, setUpdating] = useState(false);

    const wishes = data?.wishes ?? [];
    const safeIndex = Math.min(Math.max(index, 0), wishes.length - 1);
    const current = wishes[safeIndex];

    const changeWish = useCallback(
        (newIndex: number) => {
            if (newIndex === safeIndex || updating) return;
            setDirection(newIndex > safeIndex ? 'right' : 'left');
            setUpdating(true);
            // сбрасываем категорийный фильтр при смене цели
            setFilters((prev) => ({ ...prev, categoryFilter: '' }));
            requestAnimationFrame(() => {
                setIndex(newIndex);
                requestAnimationFrame(() => {
                    window.setTimeout(() => setUpdating(false), 140);
                });
            });
        },
        [safeIndex, updating, setFilters]
    );

    return {
        wishes,
        safeIndex,
        current,
        changeWish,
        direction,
        updating,
    };
}