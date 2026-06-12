import { useMemo } from 'react';
import type { Equivalent, ExpenseCategory } from '../../../types/api';
import type { CalculatorFilters } from '../types';

export function useCalculatorEquivalents(
    allEquivalents: Equivalent[],
    filters: CalculatorFilters
) {
    const { categoryFilter, excludedKeys, selectedEquivTitle } = filters;

    const equivKey = (e: Equivalent) => `${e.expense_title}-${e.expense_created_at}`;

    const visibleEquivs = useMemo(() => {
        if (!categoryFilter) return allEquivalents;
        return allEquivalents.filter((e) => e.category === categoryFilter);
    }, [allEquivalents, categoryFilter]);

    const activeEquivs = useMemo(
        () => allEquivalents.filter((e) => !excludedKeys.has(equivKey(e))),
        [allEquivalents, excludedKeys]
    );

    const activeVisible = useMemo(
        () => visibleEquivs.filter((e) => !excludedKeys.has(equivKey(e))),
        [visibleEquivs, excludedKeys]
    );

    const best = useMemo(() => {
        if (selectedEquivTitle) {
            const selected = activeEquivs.find((e) => e.expense_title === selectedEquivTitle);
            if (selected) return selected;
        }
        return activeVisible.find((e) => e.is_best) ?? activeVisible[0];
    }, [activeVisible, activeEquivs, selectedEquivTitle]);

    const availableCategories = useMemo(() => {
        const cats = new Set<ExpenseCategory>();
        allEquivalents.forEach((e) => cats.add(e.category));
        return Array.from(cats).sort();
    }, [allEquivalents]);

    return {
        visibleEquivs,
        activeEquivs,
        activeVisible,
        best,
        availableCategories,
        equivKey,
    };
}