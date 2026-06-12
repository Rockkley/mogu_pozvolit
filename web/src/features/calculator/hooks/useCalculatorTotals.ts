import { useMemo } from 'react';
import type { Equivalent } from '../../../types/api';
import { WEEKS_PER_MONTH, DAYS_PER_MONTH } from '../constants';

interface Totals {
    oneTimeTotal: number;
    monthlyTotal: number;
    weeklyTotal: number; // теперь обязательное поле
}

function computeTotals(equivalents: Equivalent[]): Totals {
    let oneTimeTotal = 0;
    let monthlyTotal = 0;
    let weeklyTotal = 0;
    for (const eq of equivalents) {
        if (eq.expense_kind === 'recurring') {
            const price = eq.expense_price_base;
            if (eq.period === 'monthly') {
                monthlyTotal += price;
            } else if (eq.period === 'weekly') {
                weeklyTotal += price;
                monthlyTotal += price * WEEKS_PER_MONTH;
            } else if (eq.period === 'every_n_days' && eq.period_days && eq.period_days > 0) {
                monthlyTotal += (price / eq.period_days) * DAYS_PER_MONTH;
            }
        } else {
            oneTimeTotal += eq.expense_price_base;
        }
    }
    return { oneTimeTotal, monthlyTotal, weeklyTotal };
}

export function useCalculatorTotals(
    activeVisible: Equivalent[],
    activeEquivs: Equivalent[],
    categoryFilter: string
) {
    const categoryTotals = useMemo(() => {
        if (!categoryFilter) return { oneTimeTotal: 0, monthlyTotal: 0, weeklyTotal: 0 };
        return computeTotals(activeVisible);
    }, [activeVisible, categoryFilter]);

    const effectiveSummary = useMemo(
        () => computeTotals(activeEquivs),
        [activeEquivs]
    );

    return { categoryTotals, effectiveSummary };
}