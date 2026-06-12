import { useState, useRef, useEffect, useCallback } from 'react';
import type { Equivalent, ExpenseCategory } from '../../../types/api';
import { categoryEmoji, categoryLabel } from '../../../utils/categories';
import { EquivalentRow } from './EquivalentRow';

interface EquivalentListProps {
    equivalents: Equivalent[];
    sortOrder: 'asc' | 'desc';
    onToggleSort: () => void;
    categoryFilter: string;
    onCategoryChange: (category: string) => void;
    availableCategories: string[];
    selectedTitle: string | null;
    onSelect: (title: string) => void;
    excludedKeys: Set<string>;
    onToggleExclude: (key: string) => void;
}

export function EquivalentList({
                                   equivalents,
                                   sortOrder,
                                   onToggleSort,
                                   categoryFilter,
                                   onCategoryChange,
                                   availableCategories,
                                   selectedTitle,
                                   onSelect,
                                   excludedKeys,
                                   onToggleExclude,
                               }: EquivalentListProps) {
    const [filterOpen, setFilterOpen] = useState(false);
    const [hintVisible, setHintVisible] = useState(false);
    const hintRef = useRef<HTMLDivElement>(null);
    const hintButtonRef = useRef<HTMLButtonElement>(null);

    const showFilter = availableCategories.length > 1;

    const title = categoryFilter
        ? `${categoryEmoji(categoryFilter as ExpenseCategory)} ${categoryLabel(categoryFilter as ExpenseCategory)}`
        : 'Все варианты';

    const closeHint = useCallback(() => {
        setHintVisible(false);
    }, []);

    const toggleHint = useCallback(() => {
        setHintVisible(prev => !prev);
    }, []);

    const handleHintAnimationEnd = useCallback(() => {
        setHintVisible(false);
    }, []);

    useEffect(() => {
        if (!hintVisible) return;

        const handleClickOutside = (e: MouseEvent) => {
            const target = e.target as Node;
            if (
                hintRef.current && !hintRef.current.contains(target) &&
                hintButtonRef.current && !hintButtonRef.current.contains(target)
            ) {
                closeHint();
            }
        };

        document.addEventListener('mousedown', handleClickOutside);
        return () => document.removeEventListener('mousedown', handleClickOutside);
    }, [hintVisible, closeHint]);

    return (
        <section className="calc-all" aria-label="Все варианты">
            <div className="calc-all-head">
                <h2 className="calc-all-title">{title}</h2>
                <div className="calc-all-actions">
                    <button
                        ref={hintButtonRef}
                        type="button"
                        className="calc-sort-btn calc-hint-btn"
                        onClick={toggleHint}
                        aria-label="Подсказка по исключению трат"
                    >
                        ?
                    </button>
                    {showFilter && (
                        <div style={{ position: 'relative' }}>
                            <button
                                type="button"
                                className={`calc-sort-btn ${categoryFilter ? 'active' : ''}`}
                                onClick={() => setFilterOpen(prev => !prev)}
                                aria-label="Фильтр по категории"
                            >
                                ⚙
                            </button>
                            {filterOpen && (
                                <div className="calc-category-dropdown">
                                    <button
                                        onClick={() => { onCategoryChange(''); setFilterOpen(false); }}
                                        className={`calc-category-dropdown__item${categoryFilter === '' ? ' calc-category-dropdown__item--active' : ''}`}
                                    >
                                        Все категории
                                    </button>
                                    {availableCategories.map(cat => (
                                        <button
                                            key={cat}
                                            onClick={() => { onCategoryChange(cat); setFilterOpen(false); }}
                                            className={`calc-category-dropdown__item${categoryFilter === cat ? ' calc-category-dropdown__item--active' : ''}`}
                                        >
                                            {categoryEmoji(cat as ExpenseCategory)} {categoryLabel(cat as ExpenseCategory)}
                                        </button>
                                    ))}
                                </div>
                            )}
                        </div>
                    )}
                    {equivalents.length > 1 && (
                        <button
                            type="button"
                            className={`calc-sort-btn ${sortOrder}`}
                            onClick={onToggleSort}
                            aria-label="Изменить сортировку"
                        >
                            {sortOrder === 'asc' ? '↑' : '↓'}
                        </button>
                    )}

                    {hintVisible && (
                        <div
                            ref={hintRef}
                            className="calc-hint-popover calc-hint-popover--visible"
                            onClick={closeHint}
                            onAnimationEnd={handleHintAnimationEnd}
                        >
                            Долгое нажатие на трату исключит её из расчёта.
                        </div>
                    )}
                </div>
            </div>
            {equivalents.map(e => (
                <EquivalentRow
                    key={`${e.expense_title}-${e.expense_created_at}`}
                    equivalent={e}
                    isSelected={selectedTitle === e.expense_title}
                    isExcluded={excludedKeys.has(`${e.expense_title}-${e.expense_created_at}`)}
                    onSelect={onSelect}
                    onToggleExclude={onToggleExclude}
                />
            ))}
        </section>
    );
}