import { useState, useCallback, useEffect, useMemo } from 'react';
import type { CalculateResult, ExpenseTab } from '../../types/api';
import type { CalculatorFilters } from './types';
import { useCalculatorWish } from './hooks/useCalculatorWish';
import { useCalculatorEquivalents } from './hooks/useCalculatorEquivalents';
import { useCalculatorTotals } from './hooks/useCalculatorTotals';
import { CalculatorScreen } from './CalculatorScreen';

interface CalculatorContainerProps {
    onFetchTab: (tab: ExpenseTab) => Promise<CalculateResult | null>;
    onBack: () => void;
}

export function CalculatorContainer({ onFetchTab, onBack }: CalculatorContainerProps) {
    const [data, setData] = useState<CalculateResult | null>(null);
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState<string | null>(null);
    const [sortOrder, setSortOrder] = useState<'asc' | 'desc'>('desc');
    const [filters, setFilters] = useState<CalculatorFilters>({
        tab: 'all',
        categoryFilter: '',
        selectedEquivTitle: null,
        excludedKeys: new Set<string>(),
    });

    const { tab, categoryFilter, selectedEquivTitle, excludedKeys } = filters;

    // Загрузка данных
    const fetchTab = useCallback(async (t: ExpenseTab) => {
        setLoading(true);
        setError(null);
        try {
            const result = await onFetchTab(t);
            setData(result);
        } catch (err) {
            setError(err instanceof Error ? err.message : 'Ошибка загрузки');
        } finally {
            setLoading(false);
        }
    }, [onFetchTab]);

    useEffect(() => {
        void fetchTab(tab);
    }, [tab, fetchTab]);

    // Сброс фильтров при смене вкладки
    const handleTabClick = (newTab: ExpenseTab) => {
        if (newTab === tab) return;
        setFilters({
            tab: newTab,
            categoryFilter: '',
            selectedEquivTitle: null,
            excludedKeys: new Set(),
        });
        setSortOrder('desc');
    };

    const { wishes, safeIndex, current, changeWish, direction, updating } = useCalculatorWish({
        data,
        setFilters,
    });

    // Получаем эквиваленты для текущего желания
    const currentAllEquivs = useMemo(() => {
        return current?.equivalents.filter(e => e.count > 0) ?? [];
    }, [current]);

    const {
        visibleEquivs,
        activeVisible,
        activeEquivs,
        best,
        availableCategories,
    } = useCalculatorEquivalents(currentAllEquivs, filters);

    const { categoryTotals, effectiveSummary } = useCalculatorTotals(
        activeVisible,
        activeEquivs,
        categoryFilter
    );

    // Автовыбор лучшего
    useEffect(() => {
        if (best && !selectedEquivTitle) {
            setFilters(prev => ({ ...prev, selectedEquivTitle: best.expense_title }));
        }
    }, [best, selectedEquivTitle]);

    // Сброс выбора при исключении
    useEffect(() => {
        if (selectedEquivTitle) {
            const stillExists = activeEquivs.some(e => e.expense_title === selectedEquivTitle);
            if (!stillExists) {
                setFilters(prev => ({ ...prev, selectedEquivTitle: null }));
            }
        }
    }, [selectedEquivTitle, activeEquivs]);

    const sortedEquivs = useMemo(() => {
        const arr = [...visibleEquivs];
        arr.sort((a, b) => (sortOrder === 'asc' ? a.count - b.count : b.count - a.count));
        return arr;
    }, [visibleEquivs, sortOrder]);

    const handleSelectEquiv = useCallback((title: string) => {
        setFilters(prev => ({ ...prev, selectedEquivTitle: title }));
    }, []);

    const handleToggleExclude = useCallback((key: string) => {
        setFilters(prev => {
            const next = new Set(prev.excludedKeys);
            if (next.has(key)) {
                next.delete(key);
            } else {
                next.add(key);
                if (prev.selectedEquivTitle && key.startsWith(prev.selectedEquivTitle + '-')) {
                    return { ...prev, excludedKeys: next, selectedEquivTitle: null };
                }
            }
            return { ...prev, excludedKeys: next };
        });
    }, []);

    const handleCategoryChange = useCallback((cat: string) => {
        setFilters(prev => ({ ...prev, categoryFilter: cat }));
    }, []);

    const ratesDate = data?.rates_updated_at ? formatRateUpdateDate(data.rates_updated_at) : undefined;

    return (
        <CalculatorScreen
            loading={loading}
            error={error}
            activeTab={tab}
            wishes={wishes}
            safeIndex={safeIndex}
            current={current}
            sortOrder={sortOrder}
            direction={direction}
            updating={updating}
            categoryFilter={categoryFilter}
            selectedEquivTitle={selectedEquivTitle}
            excludedKeys={excludedKeys}
            best={best}
            sortedEquivs={sortedEquivs}
            availableCategories={availableCategories}
            categoryTotals={categoryTotals}
            effectiveSummary={effectiveSummary}
            ratesDate={ratesDate}
            baseCurrency={data?.base_currency ?? 'RUB'}
            onBack={onBack}
            onTabClick={handleTabClick}
            onSortToggle={() => setSortOrder(p => (p === 'asc' ? 'desc' : 'asc'))}
            onChangeWish={changeWish}
            onSelectEquiv={handleSelectEquiv}
            onToggleExclude={handleToggleExclude}
            onCategoryChange={handleCategoryChange}
            onRetry={() => fetchTab(tab)}
        />
    );
}

function formatRateUpdateDate(unixSeconds: number): string {
    return new Intl.DateTimeFormat('ru-RU', {
        dateStyle: 'short',
        timeStyle: 'short',
    }).format(new Date(unixSeconds * 1000));
}