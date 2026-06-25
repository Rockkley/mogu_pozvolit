import { useState, useRef, useEffect } from 'react';
import { formatMoney } from '../utils/format';
import { yearsLabel, monthsLabel } from '../utils/homeDisplay';

// ── Типы ──────────────────────────────────────────────────────────────────────

export interface BadgeData {
    months: number;
    k: number;
    safeSavings: number;
    freeCashFlow: number;
    salaryBase: number;
    cushionBase: number;
    cushionMonths: number;
    monthlyExpenses: number;
    goalPriceBase: number;
    base: string;
}

type DangerLevel = 'green' | 'orange' | 'red';

function getDangerLevel(
    required: number,
    safeSavings: number,
    freeCashFlow: number,
    cushionEnabled: boolean,
): DangerLevel {
    if (freeCashFlow <= 0) return 'red';
    if (required > freeCashFlow) return 'red';
    if (cushionEnabled && required > safeSavings) return 'orange';
    return 'green';
}

const DANGER_COLOR: Record<DangerLevel, string> = {
    green:  'var(--green)',
    orange: 'var(--orange)',
    red:    'var(--red)',
};

const DANGER_LABEL: Record<DangerLevel, string> = {
    green:  'Безопасно',
    orange: 'Рискованно',
    red:    'Невозможно',
};

const DANGER_HINT: Record<DangerLevel, string> = {
    green:  'Цель достижима, подушка не пострадает',
    orange: 'Придётся откладывать больше «безопасного» порога - подушка под угрозой',
    red:    'Свободного остатка не хватает для достижения цели в этот срок',
};

function cushionStatusText(k: number): string {
    if (k < 0.25) return 'Нужно пополнить';
    if (k < 0.5)  return 'Минимальная';
    if (k < 0.75) return 'Хорошая';
    return 'Отличная';
}

function kColor(k: number): string {
    const t = Math.max(0, Math.min(1, k));
    if (t < 0.25) return 'var(--red)';
    if (t < 0.5) return 'var(--orange)';
    if (t < 0.75) return 'var(--purple)';
    return 'var(--green)';
}

function formatBadgeMonths(months: number): string {
    if (months < 12) return `${months} мес.`;

    const years = Math.floor(months / 12);
    const rem   = months % 12;
    const yearStr = `${years} ${yearsLabel(years)}`;

    if (rem === 0) return yearStr;
    return `${yearStr} ${rem} ${monthsLabel(rem)}`;
}

// ── Компонент ─────────────────────────────────────────────────────────────────

interface SavingsModalProps {
    badge: BadgeData;
    wishTitle: string;
    onClose: () => void;
}

export function SavingsModal({ badge, wishTitle, onClose }: SavingsModalProps) {
    const {
        months: naturalMonths,
        k,
        safeSavings,
        freeCashFlow,
        salaryBase,
        cushionBase,
        cushionMonths,
        monthlyExpenses,
        goalPriceBase,
        base,
    } = badge;

    // Если естественный срок 0 (накопить невозможно), стартуем с 1 месяца
    const initialMonths = naturalMonths > 0 ? naturalMonths : 1;
    const [targetMonths, setTargetMonths] = useState(initialMonths);
    const [cushionEnabled, setCushionEnabled] = useState(true);
    const [showHelp, setShowHelp] = useState(false);
    const helpRef = useRef<HTMLDivElement>(null);
    const helpButtonRef = useRef<HTMLButtonElement>(null);
    const helpTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);

    // Закрытие подсказки (сброс таймера)
    const closeHelp = () => {
        setShowHelp(false);
        if (helpTimerRef.current) {
            clearTimeout(helpTimerRef.current);
            helpTimerRef.current = null;
        }
    };

    // Автоматическое закрытие через 15 секунд
    useEffect(() => {
        if (!showHelp) return;

        helpTimerRef.current = setTimeout(() => {
            setShowHelp(false);
        }, 15000);

        const handleClickOutside = (e: MouseEvent) => {
            const target = e.target as Node;
            if (
                helpRef.current && !helpRef.current.contains(target) &&
                helpButtonRef.current && !helpButtonRef.current.contains(target)
            ) {
                closeHelp();
            }
        };

        document.addEventListener('mousedown', handleClickOutside);
        return () => {
            document.removeEventListener('mousedown', handleClickOutside);
            if (helpTimerRef.current) clearTimeout(helpTimerRef.current);
        };
    }, [showHelp]);

    // Максимальное значение слайдера (не меньше 60, и с запасом)
    const sliderMax = Math.min(240, Math.max(60, Math.ceil((naturalMonths || 12) * 2)));

    const effectiveSafe = cushionEnabled ? safeSavings : freeCashFlow;
    const required = goalPriceBase / targetMonths;

    const danger = getDangerLevel(required, effectiveSafe, freeCashFlow, cushionEnabled);
    const dangerColor = DANGER_COLOR[danger];

    // Полоса прогресса: при отсутствии остатка не рисуем, показываем текст
    const barFillPct = freeCashFlow > 0
        ? Math.min(100, (required / freeCashFlow) * 100)
        : 100;

    const safeMarkerPct = freeCashFlow > 0 && cushionEnabled
        ? Math.min(100, (effectiveSafe / freeCashFlow) * 100)
        : 0;

    const cushionMonthsLabel = isFinite(cushionMonths)
        ? `${cushionMonths.toFixed(1)} мес. расходов`
        : '≥ 6 мес. расходов';

    return (
        <div
            className="modal-backdrop"
            role="presentation"
            onMouseDown={(e) => { if (e.target === e.currentTarget) onClose(); }}
        >
            <section className="modal savings-modal" role="dialog" aria-modal aria-labelledby="sm-title">
                {/* Заголовок с кнопкой помощи */}
                <div className="modal-head">
                    <div className="sm-title-row">
                        <h2 id="sm-title">Прогноз накоплений</h2>
                        <button
                            ref={helpButtonRef}
                            type="button"
                            className="sm-help-btn"
                            onClick={() => setShowHelp(!showHelp)}
                            aria-label="Что такое K и подушка?"
                        >
                            ?
                        </button>
                    </div>
                    <button className="modal-close" type="button" onClick={onClose} aria-label="Закрыть">×</button>
                </div>

                {/* Всплывающая подсказка поверх контента */}
                {showHelp && (
                    <div ref={helpRef} className="sm-help-overlay">
                        <div className="sm-help-popover">
                            <p>
                                <strong>Коэффициент k</strong> — доля свободных денег, которую безопасно откладывать на цель.
                            </p>
                            <p>
                                Чем больше ваша подушка безопасности (в месяцах расходов), тем выше k и тем быстрее накопление без ущерба для резерва.
                            </p>
                            <p>
                                При отключении учёта подушки весь свободный остаток направляется на цель (k = 1), но это может быть рискованно.
                            </p>
                            <button
                                type="button"
                                className="sm-help-close-btn"
                                onClick={closeHelp}
                            >
                                Понятно
                            </button>
                        </div>
                    </div>
                )}

                <p className="sm-goal-label">
                    Цель: <strong>{wishTitle}</strong> — {formatMoney(goalPriceBase, base)}
                </p>

                {/* Слайдер срока */}
                <div className="sm-slider-block">
                    <div className="sm-slider-header">
                        <span className="sm-slider-title">Накопить за</span>
                        <span className="sm-slider-value" style={{ color: dangerColor }}>
                            {formatBadgeMonths(targetMonths)}
                        </span>
                    </div>
                    <input
                        className="sm-slider"
                        type="range"
                        min={1}
                        max={sliderMax}
                        step={1}
                        value={targetMonths}
                        onChange={(e) => setTargetMonths(Number(e.target.value))}
                        aria-label="Срок накоплений в месяцах"
                        style={{ '--slider-color': dangerColor } as React.CSSProperties}
                    />
                    <div className="sm-slider-ticks">
                        <span>1 мес.</span>
                        <span>{formatBadgeMonths(Math.round(sliderMax / 2))}</span>
                        <span>{formatBadgeMonths(sliderMax)}</span>
                    </div>
                </div>

                {/* Индикатор опасности */}
                <div className="sm-danger-block" style={{ borderColor: dangerColor }}>
                    <div className="sm-danger-header">
                        <span className="sm-danger-dot" style={{ background: dangerColor }} aria-hidden />
                        <span className="sm-danger-level" style={{ color: dangerColor }}>
                            {freeCashFlow <= 0 ? 'Невозможно' : DANGER_LABEL[danger]}
                        </span>
                    </div>
                    <p className="sm-danger-hint">
                        {freeCashFlow <= 0
                            ? 'Ваши расходы превышают доходы, свободных средств нет'
                            : DANGER_HINT[danger]
                        }
                    </p>
                    {freeCashFlow > 0 ? (
                        <div className="sm-bar-wrap" role="img" aria-label={`Требуется ${Math.round(barFillPct)}% от свободного остатка`}>
                            {cushionEnabled && safeMarkerPct < 100 && (
                                <div
                                    className="sm-bar-marker"
                                    style={{ left: `${safeMarkerPct}%` }}
                                    title={`Безопасный порог: ${formatMoney(effectiveSafe, base)}/мес`}
                                />
                            )}
                            <div className="sm-bar-fill" style={{ width: `${barFillPct}%`, background: dangerColor }} />
                        </div>
                    ) : (
                        <p className="sm-muted-text" style={{ marginTop: 8 }}>
                            Свободный остаток отсутствует — откладывать нечего
                        </p>
                    )}
                </div>

                {/* Ключевые цифры — две колонки */}
                <div className="sm-section">
                    <p className="sm-section-label">Расчёт</p>
                    <div className="sm-calc-grid">
                        <div className="sm-calc-cell">
                            <span className="sm-calc-label">Нужно откладывать</span>
                            <span className="sm-calc-value" style={{ color: dangerColor }}>
                                {formatMoney(required, base)}/мес
                            </span>
                        </div>
                        <div className="sm-calc-cell">
                            <span className="sm-calc-label">
                                {cushionEnabled ? 'Безопасный порог' : 'Доступно'}
                            </span>
                            <span className="sm-calc-value">
                                {freeCashFlow > 0
                                    ? formatMoney(effectiveSafe, base) + '/мес'
                                    : '0/мес'
                                }
                            </span>
                        </div>
                    </div>
                </div>

                {/* Компактный денежный поток */}
                <div className="sm-section">
                    <p className="sm-section-label">Денежный поток</p>
                    <div className="sm-flow">
                        <div className="sm-flow-item">
                            <span className="sm-flow-number">{formatMoney(salaryBase, base)}</span>
                            <span className="sm-flow-label">зарплата</span>
                        </div>
                        <span className="sm-flow-operator">–</span>
                        <div className="sm-flow-item">
                            <span className="sm-flow-number">{formatMoney(monthlyExpenses, base)}</span>
                            <span className="sm-flow-label">расходы</span>
                        </div>
                        <span className="sm-flow-operator">=</span>
                        <div className="sm-flow-item">
                            <span className="sm-flow-number" style={{ color: freeCashFlow < 0 ? 'var(--red)' : undefined }}>
                                {formatMoney(freeCashFlow, base)}
                            </span>
                            <span className="sm-flow-label">остаток</span>
                        </div>
                    </div>
                </div>

                {/* Подушка безопасности */}
                <div className="sm-section">
                    <div className="sm-section-header">
                        <p className="sm-section-label">Подушка безопасности</p>
                        <label className="sm-checkbox-row">
                            <input
                                type="checkbox"
                                className="sm-checkbox"
                                checked={cushionEnabled}
                                onChange={(e) => setCushionEnabled(e.target.checked)}
                            />
                            <span className="sm-checkbox-label">Учитывать</span>
                        </label>
                    </div>

                    {cushionEnabled && (
                        <div className="sm-calc-grid" style={{ marginTop: 8 }}>
                            <div className="sm-calc-cell">
                                <span className="sm-calc-label">Размер</span>
                                <span className="sm-calc-value">{formatMoney(cushionBase, base)}</span>
                            </div>
                            <div className="sm-calc-cell">
                                <span className="sm-calc-label">Покрытие</span>
                                <span className="sm-calc-value">{cushionMonthsLabel}</span>
                            </div>
                            <div className="sm-calc-cell" style={{ gridColumn: 'span 2', flexDirection: 'row', alignItems: 'center', gap: 8 }}>
                                <span className="sm-calc-label" style={{ flex: 'none' }}>Оценка</span>
                                <span className="sm-calc-value" style={{ fontSize: 13, fontFamily: 'inherit' }}>
                                    k = {Math.round(k * 100)}%
                                </span>
                                <span className="sm-badge" style={{ background: kColor(k), fontSize: 10, padding: '2px 6px' }}>
                                    {cushionStatusText(k)}
                                </span>
                            </div>
                        </div>
                    )}

                    {!cushionEnabled && (
                        <p className="sm-muted-text" style={{ marginTop: 4 }}>
                            Подушка исключена — весь остаток идёт на накопления
                        </p>
                    )}
                </div>

                {!cushionBase && (
                    <p className="sm-tip">
                        💡 Укажите размер подушки в Настройках — прогноз станет точнее.
                    </p>
                )}
            </section>
        </div>
    );
}