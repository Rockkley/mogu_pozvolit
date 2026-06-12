import type { ExpenseTab } from '../../types/api';

export interface CalculatorFilters {
    tab: ExpenseTab;
    categoryFilter: string;
    selectedEquivTitle: string | null;
    excludedKeys: Set<string>;
}