import { useState, useCallback, useRef, useMemo, useEffect } from 'react';
import { TopBar } from '../../components/TopBar';
import { itemApi, userApi } from '../../api/services';
import type { AuthSession, ExpenseCategory, Item, RecurringPeriod } from '../../types/api';
import { categoryEmoji, categoryLabel } from '../../utils/categories';
import { formatMoney } from '../../utils/format';
import { formatPriceInput, parsePriceInput } from '../../utils/price';

// ── Step catalogue ────────────────────────────────────────────────────────────

interface AuditSuggestion {
    id: string;
    title: string;
    emoji: string;
    category: ExpenseCategory;
    period: RecurringPeriod;
}

interface AuditStepDef {
    id: string;
    title: string;
    emoji: string;
    hint: string;
    suggestions: AuditSuggestion[];
}

const STEPS: AuditStepDef[] = [
    {
        id: 'housing',
        title: 'Жильё',
        emoji: '🏠',
        hint: 'Проверьте, есть ли у вас:',
        suggestions: [
            { id: 'rent',      title: 'Аренда жилья',               emoji: '🔑', category: 'rent',         period: 'monthly' },
            { id: 'mortgage',  title: 'Ипотека',                    emoji: '🏦', category: 'loan',         period: 'monthly' },
            { id: 'utilities', title: 'Коммунальные платежи (ЖКХ)',  emoji: '💡', category: 'utilities',    period: 'monthly' },
        ],
    },
    {
        id: 'connectivity',
        title: 'Связь и цифровые сервисы',
        emoji: '📡',
        hint: 'Возможно у вас есть:',
        suggestions: [
            { id: 'mobile',    title: 'Мобильная связь',            emoji: '📞', category: 'internet',     period: 'monthly' },
            { id: 'home_inet', title: 'Домашний интернет',          emoji: '🌐', category: 'internet',     period: 'monthly' },
            { id: 'tv',        title: 'Телевидение',                emoji: '📺', category: 'subscription', period: 'monthly' },
            { id: 'vpn',       title: 'VPN',                        emoji: '🔒', category: 'subscription', period: 'monthly' },
            { id: 'cloud',     title: 'Облачные сервисы',           emoji: '☁️', category: 'subscription', period: 'monthly' },
        ],
    },
    {
        id: 'subscriptions',
        title: 'Подписки',
        emoji: '🎵',
        hint: 'Проверьте подписки:',
        suggestions: [
            { id: 'video',  title: 'Видео (YouTube, Кинопоиск…)',  emoji: '🎬', category: 'subscription', period: 'monthly' },
            { id: 'music',  title: 'Музыка (Яндекс, Spotify…)',    emoji: '🎵', category: 'subscription', period: 'monthly' },
            { id: 'games',  title: 'Игры (PS Plus, Game Pass…)',    emoji: '🎮', category: 'subscription', period: 'monthly' },
            { id: 'edu',    title: 'Обучение (курсы, приложения)',  emoji: '📚', category: 'education',    period: 'monthly' },
            { id: 'ai',     title: 'AI-сервисы (ChatGPT…)',         emoji: '🤖', category: 'subscription', period: 'monthly' },
        ],
    },
    {
        id: 'obligations',
        title: 'Финансовые обязательства',
        emoji: '💳',
        hint: 'Возможные обязательства:',
        suggestions: [
            { id: 'consumer_loan', title: 'Потребительский кредит',     emoji: '💰', category: 'loan',      period: 'monthly' },
            { id: 'installment',   title: 'Рассрочка',                  emoji: '🛍️', category: 'loan',      period: 'monthly' },
            { id: 'car_loan',      title: 'Автокредит',                 emoji: '🚗', category: 'loan',      period: 'monthly' },
            { id: 'insurance',     title: 'Страховка (ОСАГО, КАСКО…)',  emoji: '🛡️', category: 'insurance', period: 'monthly' },
        ],
    },
    {
        id: 'discovery',
        title: 'Проверка забытых расходов',
        emoji: '🔍',
        hint: 'Не забыли что-нибудь?',
        suggestions: [
            { id: 'banking',   title: 'Банковское обслуживание', emoji: '🏦', category: 'other',        period: 'monthly' },
            { id: 'intercom',  title: 'Домофон / охрана',        emoji: '🔔', category: 'utilities',    period: 'monthly' },
            { id: 'coffee',    title: 'Кофе навынос',            emoji: '☕', category: 'food',         period: 'monthly' },
            { id: 'delivery',  title: 'Доставка еды',            emoji: '🍕', category: 'food',         period: 'monthly' },
            { id: 'gym_fee',   title: 'Спортзал / секции',       emoji: '🏋️', category: 'gym',          period: 'monthly' },
            { id: 'other_dig', title: 'Другие сервисы',          emoji: '💻', category: 'subscription', period: 'monthly' },
        ],
    },
];

// ── Types ─────────────────────────────────────────────────────────────────────

interface StepItem {
    key: string;
    title: string;
    selected: boolean;
    priceText: string;
    currency: string;
    category: ExpenseCategory;
    period: RecurringPeriod;
    isCustom: boolean;
}

interface CreatedItem {
    id: string;
    title: string;
    price: number;
    currency: string;
    category: ExpenseCategory;
}

interface CategoryGroup {
    category: ExpenseCategory;
    total: number;
    count: number;
}

type Phase = 'start' | 'step' | 'results';

export interface AuditScreenProps {
    session: AuthSession;
    existingExpenses: Item[];
    defaultCurrency: string;
    currencies: string[];
    displayCurrency: string;
    activeFavoriteExpenseId: string;
    onFavoriteExpenseChange: (id: string) => void;
    refreshItems: () => Promise<void>;
    onBack: () => void;
    onGoToExpenses: () => void;
    onDone: () => void;
    onMessage: (msg: string, tone: 'ok' | 'err') => void;
    onDisplayCurrencyChange: (currency: string) => void;
}

// ── Helpers ───────────────────────────────────────────────────────────────────

function norm(s: string): string {
    return s.trim().toLowerCase();
}

function pluralRaskhod(n: number): string {
    const m10 = n % 10;
    const m100 = n % 100;
    if (m10 === 1 && m100 !== 11) return 'расход';
    if (m10 >= 2 && m10 <= 4 && (m100 < 12 || m100 > 14)) return 'расхода';
    return 'расходов';
}

function groupByCategory(items: CreatedItem[], convert: (amount: number, from: string) => number): CategoryGroup[] {
    const map = new Map<ExpenseCategory, CategoryGroup>();
    for (const item of items) {
        const g = map.get(item.category) ?? { category: item.category, total: 0, count: 0 };
        g.total += convert(item.price, item.currency);
        g.count += 1;
        map.set(item.category, g);
    }
    return Array.from(map.values()).sort((a, b) => b.total - a.total);
}

function initStep(step: AuditStepDef, existing: Item[], defaultCurrency: string): StepItem[] {
    return step.suggestions.map(s => {
        const existingItem = existing.find(
            e => norm(e.title) === norm(s.title) && e.expense_kind === 'recurring',
        );
        return {
            key: s.id,
            title: s.title,
            selected: existingItem !== undefined,
            priceText: existingItem ? formatPriceInput(existingItem.price) : '',
            currency: existingItem?.currency ?? defaultCurrency,
            category: s.category,
            period: s.period,
            isCustom: false,
        };
    });
}

// ── Component ─────────────────────────────────────────────────────────────────

export function AuditScreen({
                                session,
                                existingExpenses,
                                defaultCurrency,
                                currencies,
                                displayCurrency,
                                activeFavoriteExpenseId,
                                onFavoriteExpenseChange,
                                refreshItems,
                                onBack,
                                onGoToExpenses,
                                onDone,
                                onMessage,
                                onDisplayCurrencyChange,
                            }: AuditScreenProps) {
    const [conversionCurrency, setConversionCurrency] = useState(displayCurrency);
    const [localRates, setLocalRates] = useState<Record<string, number>>({});
    const nextKeyRef = useRef(0);

    const [localExpenses, setLocalExpenses] = useState<Item[]>(existingExpenses);
    const localExpensesRef = useRef<Item[]>(existingExpenses);

    const mountSessionRef = useRef(session);
    const mountDefaultCurrencyRef = useRef(defaultCurrency);

    const [phase, setPhase] = useState<Phase>('start');
    const [stepIndex, setStepIndex] = useState(0);
    const [stepStates, setStepStates] = useState<StepItem[][]>(
        () => STEPS.map(step => initStep(step, existingExpenses, defaultCurrency)),
    );
    const [allCreated, setAllCreated] = useState<CreatedItem[]>([]);
    const [submitting, setSubmitting] = useState(false);

    // ── Загрузка курсов ───────────────────────────────────────────────────────
    useEffect(() => {
        let cancelled = false;
        itemApi
            .currencies(conversionCurrency)
            .then(resp => {
                if (!cancelled) setLocalRates(resp.rates ?? {});
            })
            .catch(() => {
                if (!cancelled) setLocalRates({});
            });
        return () => { cancelled = true; };
    }, [conversionCurrency]);

    // ── Получение свежих расходов при монтировании ─────────────────────────────
    useEffect(() => {
        const userId = mountSessionRef.current.userId;
        const defCurrency = mountDefaultCurrencyRef.current;

        itemApi.list(userId, 'expenses', 'RUB')
            .then(response => {
                const fresh = response.items;
                localExpensesRef.current = fresh;
                setLocalExpenses(fresh);
                setStepStates(STEPS.map(step => initStep(step, fresh, defCurrency)));
            })
            .catch(() => {});
    }, []);

    // ── Конвертация ──────────────────────────────────────────────────────────
    const convert = useCallback(
        (amount: number, fromCurrency: string): number => {
            if (fromCurrency === conversionCurrency || amount === 0) return amount;
            const rate = localRates[fromCurrency];
            if (!rate || rate <= 0) return amount;
            return amount / rate;
        },
        [localRates, conversionCurrency],
    );

    // ── Известные названия ─────────────────────────────────────────────────────
    const knownTitles = useMemo(
        () => new Set([
            ...localExpenses.map(e => norm(e.title)),
            ...allCreated.map(e => norm(e.title)),
        ]),
        [localExpenses, allCreated],
    );

    // ── State mutators ────────────────────────────────────────────────────────

    const mutateStep = useCallback(
        (idx: number, fn: (items: StepItem[]) => StepItem[]) => {
            setStepStates(prev => {
                const next = [...prev];
                next[idx] = fn([...prev[idx]]);
                return next;
            });
        },
        [],
    );

    const toggleItem = useCallback(
        (idx: number, key: string) => {
            mutateStep(idx, items =>
                items.map(it => (it.key === key ? { ...it, selected: !it.selected } : it)),
            );
        },
        [mutateStep],
    );

    const updatePrice = useCallback(
        (idx: number, key: string, raw: string) => {
            mutateStep(idx, items =>
                items.map(it =>
                    it.key === key ? { ...it, priceText: formatPriceInput(raw) } : it,
                ),
            );
        },
        [mutateStep],
    );

    const updateCurrency = useCallback(
        (idx: number, key: string, currency: string) => {
            mutateStep(idx, items =>
                items.map(it => (it.key === key ? { ...it, currency } : it)),
            );
        },
        [mutateStep],
    );

    const updateCustomTitle = useCallback(
        (idx: number, key: string, title: string) => {
            mutateStep(idx, items =>
                items.map(it => (it.key === key ? { ...it, title } : it)),
            );
        },
        [mutateStep],
    );

    const addCustomItem = useCallback(
        (idx: number) => {
            const key = `custom_${nextKeyRef.current++}`;
            const defaultCategory: ExpenseCategory =
                STEPS[idx].suggestions[0]?.category ?? 'other';
            mutateStep(idx, items => [
                ...items,
                {
                    key,
                    title: '',
                    selected: true,
                    priceText: '',
                    currency: defaultCurrency,
                    category: defaultCategory,
                    period: 'monthly' as RecurringPeriod,
                    isCustom: true,
                },
            ]);
        },
        [mutateStep, defaultCurrency],
    );

    const removeItem = useCallback(
        (idx: number, key: string) => {
            mutateStep(idx, items => items.filter(it => it.key !== key));
        },
        [mutateStep],
    );

    // ── Сохранение одного расхода ─────────────────────────────────────────────
    const saveExpense = useCallback(
        async (
            title: string,
            price: number,
            currency: string,
            category: ExpenseCategory,
            period: RecurringPeriod,
        ): Promise<CreatedItem> => {
            const existing = localExpensesRef.current.find(
                e => norm(e.title) === norm(title) && e.expense_kind === 'recurring',
            );

            if (existing && existing.price === price && existing.currency === currency) {
                return { id: existing.id, title, price, currency, category };
            }

            if (existing) {
                await itemApi.remove(session.userId, 'expenses', existing.id);
                if (existing.id === activeFavoriteExpenseId) {
                    await userApi.update(session.userId, { favorite_expense_id: '' });
                    onFavoriteExpenseChange('');
                }
            }

            const { id } = await itemApi.add(session.userId, 'expenses', {
                title,
                price,
                currency,
                expense_kind: 'recurring',
                category,
                period,
                source: 'audit'
            });

            if (existing && existing.id === activeFavoriteExpenseId) {
                await userApi.update(session.userId, { favorite_expense_id: id });
                onFavoriteExpenseChange(id);
            }

            if (existing) {
                localExpensesRef.current = localExpensesRef.current.map(e =>
                    e.id === existing.id ? { ...e, id, price, currency, category } : e,
                );
            } else {
                localExpensesRef.current = [
                    ...localExpensesRef.current,
                    {
                        id,
                        title,
                        price,
                        currency,
                        created_at: Math.floor(Date.now() / 1000),
                        price_base: price,
                        expense_kind: 'recurring',
                        category,
                        period,
                        period_days: 0,
                    } as Item,
                ];
            }

            return { id, title, price, currency, category };
        },
        [session.userId, activeFavoriteExpenseId, onFavoriteExpenseChange],
    );

    // ── Переход к следующему шагу / завершение ────────────────────────────────
    const handleNext = useCallback(
        async (skip: boolean) => {
            const isLast = stepIndex === STEPS.length - 1;

            if (!skip) {
                const ready = stepStates[stepIndex].filter(
                    it =>
                        it.selected &&
                        it.title.trim().length > 0 &&
                        parsePriceInput(it.priceText) > 0,
                );

                if (ready.length > 0) {
                    setSubmitting(true);
                    const batch: CreatedItem[] = [];

                    for (const item of ready) {
                        try {
                            const created = await saveExpense(
                                item.title.trim(),
                                parsePriceInput(item.priceText),
                                item.currency,
                                item.category,
                                item.period,
                            );
                            batch.push(created);
                        } catch {
                            onMessage(`Не удалось обработать «${item.title.trim()}»`, 'err');
                        }
                    }

                    setAllCreated(prev => {
                        const batchTitles = new Set(batch.map(b => norm(b.title)));
                        const withoutReplaced = prev.filter(e => !batchTitles.has(norm(e.title)));
                        return [...withoutReplaced, ...batch];
                    });

                    setSubmitting(false);

                    if (batch.length > 0) {
                        const totalConverted = batch.reduce(
                            (sum, e) => sum + convert(e.price, e.currency),
                            0,
                        );
                        onMessage(
                            `Сохранено ${batch.length}\u00a0${pluralRaskhod(batch.length)} на ${formatMoney(totalConverted, conversionCurrency)}/мес`,
                            'ok',
                        );
                    }
                }
            }

            if (isLast) {
                await refreshItems();
                onDisplayCurrencyChange(conversionCurrency);
                setPhase('results');
            } else {
                setStepIndex(i => i + 1);
            }
        },
        [stepIndex, stepStates, saveExpense, convert, conversionCurrency, onMessage, refreshItems, onDisplayCurrencyChange],
    );

    // ── Переход на предыдущий шаг ─────────────────────────────────────────────
    const handlePrev = useCallback(() => {
        setStepIndex(i => i - 1);
    }, []);

    // ── Computed totals ───────────────────────────────────────────────────────

    const totalMonthlyConverted = useMemo(
        () => allCreated.reduce((sum, e) => sum + convert(e.price, e.currency), 0),
        [allCreated, convert],
    );

    const currentItems = stepStates[stepIndex] ?? [];
    const readyItems = currentItems.filter(
        it => it.selected && it.title.trim().length > 0 && parsePriceInput(it.priceText) > 0,
    );
    const stepTotalConverted = useMemo(
        () => readyItems.reduce((sum, it) => sum + convert(parsePriceInput(it.priceText), it.currency), 0),
        [readyItems, convert],
    );
    const customItems = currentItems.filter(it => it.isCustom);

    // ── Селектор валюты конвертации  ────────────
    const conversionSelector = (
        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
            <span className="f-label" style={{ margin: 0 }}>Валюта конвертации</span>
            <select
                className="f-input"
                value={conversionCurrency}
                onChange={e => setConversionCurrency(e.target.value)}
                style={{ width: 'auto', flex: 'none', padding: '4px 8px', fontSize: 13 }}
            >
                {currencies.map(c => (
                    <option key={c} value={c}>{c}</option>
                ))}
            </select>
        </div>
    );

    // ═════════════════════════════════════════════════════════════════════════
    // PHASE: start
    // ═════════════════════════════════════════════════════════════════════════

    if (phase === 'start') {
        return (
            <main className="screen audit-screen">
                <TopBar title="Финансовый аудит" onBack={onBack} />
                <div className="audit-start">
                    <div className="audit-start-icon">🔍</div>
                    <h2 className="audit-start-title">Проверим ваши регулярные расходы</h2>
                    <p className="audit-start-desc">
                        Быстро найдём регулярные платежи и покажем, сколько уходит каждый месяц.
                    </p>
                    <div className="audit-start-features">
                        {(
                            [
                                ['💳', 'Сколько денег уходит в месяц и год'],
                                ['📱', 'Какие подписки вы оплачиваете'],
                                ['📋', 'Обязательные и забытые платежи'],
                            ] as const
                        ).map(([emoji, text]) => (
                            <div className="audit-start-feature" key={text}>
                                <span className="audit-feature-emoji">{emoji}</span>
                                <span>{text}</span>
                            </div>
                        ))}
                    </div>
                    <p className="audit-start-time">⏱ Обычно занимает 2–3 минуты</p>
                    {conversionSelector}
                    <button
                        className="btn-stamp"
                        type="button"
                        onClick={() => setPhase('step')}
                    >
                        Начать аудит
                    </button>
                </div>
            </main>
        );
    }

    // ═════════════════════════════════════════════════════════════════════════
    // PHASE: results
    // ═════════════════════════════════════════════════════════════════════════

    if (phase === 'results') {
        const groups = groupByCategory(allCreated, convert);
        return (
            <main className="screen audit-screen">
                <TopBar title="Результаты аудита" onBack={onDone} />
                <div className="audit-results">
                    {allCreated.length === 0 ? (
                        <div className="audit-results-empty">
                            <span className="audit-results-empty-icon">📋</span>
                            <p>Расходы не добавлены</p>
                            <p className="audit-results-empty-sub">
                                Добавьте их вручную в разделе «Траты»
                            </p>
                        </div>
                    ) : (
                        <>
                            <div className="audit-results-hero">
                                <div className="audit-results-count">{allCreated.length}</div>
                                <div className="audit-results-count-label">
                                    {pluralRaskhod(allCreated.length)} добавлено
                                </div>
                            </div>

                            <div className="audit-results-block">
                                <p className="audit-results-section-title">Регулярные расходы</p>
                                <div className="audit-results-total-row">
                                    <span>В месяц</span>
                                    <strong>{formatMoney(totalMonthlyConverted, conversionCurrency)}</strong>
                                </div>
                                <div className="audit-results-total-row">
                                    <span>В год</span>
                                    <strong>{formatMoney(totalMonthlyConverted * 12, conversionCurrency)}</strong>
                                </div>
                            </div>

                            {groups.length > 1 && (
                                <div className="audit-results-block">
                                    <p className="audit-results-section-title">По категориям</p>
                                    {groups.map(g => (
                                        <div className="audit-results-cat-row" key={g.category}>
                                            <span>
                                                {categoryEmoji(g.category)}&ensp;
                                                {categoryLabel(g.category)}
                                            </span>
                                            <strong>{formatMoney(g.total, conversionCurrency)}/мес</strong>
                                        </div>
                                    ))}
                                </div>
                            )}

                            <div className="audit-results-block">
                                <p className="audit-results-section-title">Добавленные расходы</p>
                                <div className="audit-results-list">
                                    {allCreated.map(e => (
                                        <div className="audit-results-expense" key={e.id}>
                                            <span>{e.title}</span>
                                            <span>{formatMoney(e.price, e.currency)}/мес</span>
                                        </div>
                                    ))}
                                </div>
                            </div>
                        </>
                    )}
                </div>

                <div className="audit-results-actions">
                    <button
                        className="btn-main secondary"
                        type="button"
                        onClick={onGoToExpenses}
                    >
                        Перейти к расходам
                    </button>
                    <button className="btn-stamp" type="button" onClick={onDone}>
                        Готово
                    </button>
                </div>
            </main>
        );
    }

    // ═════════════════════════════════════════════════════════════════════════
    // PHASE: step
    // ═════════════════════════════════════════════════════════════════════════

    const step = STEPS[stepIndex];
    const progress = ((stepIndex + 1) / STEPS.length) * 100;
    const isLast = stepIndex === STEPS.length - 1;

    return (
        <main className="screen audit-screen">
            <TopBar title="Финансовый аудит" onBack={onBack} />

            <div className="audit-progress">
                <span className="audit-progress-label">
                    Шаг {stepIndex + 1} из {STEPS.length}
                </span>
                <div className="audit-progress-bar" role="progressbar" aria-valuenow={stepIndex + 1} aria-valuemax={STEPS.length}>
                    <div className="audit-progress-fill" style={{ width: `${progress}%` }} />
                </div>
                {conversionSelector}
            </div>

            <div className="audit-content">
                <div className="audit-step-header">
                    <span className="audit-step-emoji" aria-hidden>{step.emoji}</span>
                    <div>
                        <h2 className="audit-step-title">{step.title}</h2>
                        <p className="audit-step-hint">{step.hint}</p>
                    </div>
                </div>

                {/* Suggestion chips */}
                <div className="audit-chips">
                    {step.suggestions.map(s => {
                        const item = currentItems.find(it => it.key === s.id);
                        const selected = item?.selected ?? false;
                        const isDup = !selected && knownTitles.has(norm(s.title));

                        return (
                            <div
                                key={s.id}
                                className={`audit-chip-group${selected ? ' is-open' : ''}`}
                            >
                                <button
                                    type="button"
                                    className={`audit-chip${selected ? ' audit-chip--active' : ''}`}
                                    onClick={() => toggleItem(stepIndex, s.id)}
                                    aria-pressed={selected}
                                >
                                    <span className="audit-chip-emoji" aria-hidden>{s.emoji}</span>
                                    <span className="audit-chip-title">{s.title}</span>
                                    {isDup && (
                                        <span className="audit-chip-badge">уже есть</span>
                                    )}
                                    {selected && (
                                        <span className="audit-chip-check" aria-hidden>✓</span>
                                    )}
                                </button>

                                {selected && item && (
                                    <div className="audit-price-row">
                                        <input
                                            className="audit-price-input"
                                            type="text"
                                            inputMode="decimal"
                                            placeholder="Сумма в месяц"
                                            value={item.priceText}
                                            aria-label={`Сумма для «${s.title}»`}
                                            onChange={e =>
                                                updatePrice(stepIndex, s.id, e.target.value)
                                            }
                                        />
                                        <select
                                            className="audit-price-currency"
                                            value={item.currency}
                                            onChange={e =>
                                                updateCurrency(stepIndex, s.id, e.target.value)
                                            }
                                        >
                                            {currencies.map(c => (
                                                <option key={c} value={c}>{c}</option>
                                            ))}
                                        </select>
                                    </div>
                                )}
                            </div>
                        );
                    })}
                </div>

                {/* Custom items */}
                {customItems.length > 0 && (
                    <div className="audit-custom-items">
                        {customItems.map(item => (
                            <div key={item.key} className="audit-custom-item">
                                <input
                                    className="audit-custom-title"
                                    type="text"
                                    placeholder="Название расхода"
                                    value={item.title}
                                    onChange={e =>
                                        updateCustomTitle(stepIndex, item.key, e.target.value)
                                    }
                                />
                                <div className="audit-price-row audit-custom-price-row">
                                    <input
                                        className="audit-price-input"
                                        type="text"
                                        inputMode="decimal"
                                        placeholder="Сумма в месяц"
                                        value={item.priceText}
                                        onChange={e =>
                                            updatePrice(stepIndex, item.key, e.target.value)
                                        }
                                    />
                                    <select
                                        className="audit-price-currency"
                                        value={item.currency}
                                        onChange={e =>
                                            updateCurrency(stepIndex, item.key, e.target.value)
                                        }
                                    >
                                        {currencies.map(c => (
                                            <option key={c} value={c}>{c}</option>
                                        ))}
                                    </select>
                                    <button
                                        type="button"
                                        className="audit-custom-remove"
                                        onClick={() => removeItem(stepIndex, item.key)}
                                        aria-label="Удалить этот расход"
                                    >
                                        ×
                                    </button>
                                </div>
                            </div>
                        ))}
                    </div>
                )}

                <button
                    type="button"
                    className="audit-add-custom"
                    onClick={() => addCustomItem(stepIndex)}
                >
                    + Добавить другой платёж
                </button>

                {/* Running totals */}
                {(allCreated.length > 0 || readyItems.length > 0) && (
                    <div className="audit-totals">
                        {readyItems.length > 0 && (
                            <div className="audit-total-row">
                                <span>На этом шаге</span>
                                <strong>{formatMoney(stepTotalConverted, conversionCurrency)}</strong>
                            </div>
                        )}
                        {allCreated.length > 0 && (
                            <div className="audit-total-row audit-total-row--accent">
                                <span>Добавлено всего</span>
                                <strong>{formatMoney(totalMonthlyConverted, conversionCurrency)}/мес</strong>
                            </div>
                        )}
                    </div>
                )}
            </div>

            {/* ── Navigation footer ── */}
            <div className="audit-nav">
                <div style={{ display: 'flex', gap: 8 }}>
                    {stepIndex > 0 && (
                        <button
                            type="button"
                            className="btn-main secondary"
                            onClick={handlePrev}
                            disabled={submitting}
                        >
                            ← Назад
                        </button>
                    )}
                    <button
                        type="button"
                        className="btn-main audit-next-btn"
                        style={{ flex: 1 }}
                        onClick={() => void handleNext(false)}
                        disabled={submitting}
                    >
                        {submitting ? (
                            <span className="spin" />
                        ) : isLast ? (
                            'Завершить'
                        ) : (
                            'Следующий шаг →'
                        )}
                    </button>
                </div>
                <button
                    type="button"
                    className="audit-skip-btn"
                    onClick={() => void handleNext(true)}
                    disabled={submitting}
                >
                    Пропустить шаг
                </button>
            </div>
        </main>
    );
}