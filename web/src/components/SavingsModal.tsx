import { useState } from 'react';
import { formatMoney } from '../utils/format';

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
    orange: 'Придётся откладывать больше «безопасного» порога — подушка под угрозой',
    red:    'Свободного остатка не хватает для достижения цели в этот срок',
};

function cushionStatusText(k: number): string {
    if (k <= 0.3) return 'Нужно пополнить';
    if (k <= 0.5) return 'Минимальная';
    if (k <= 0.8) return 'Хорошая';
    return 'Отличная';
}

function kColor(k: number): string {
    if (k <= 0.3) return 'var(--red)';
    if (k <= 0.5) return 'var(--orange)';
    if (k <= 0.8) return 'var(--purple)';
    return 'var(--green)';
}

function formatBadgeMonths(months: number): string {
    if (months <= 24) return `${months} мес.`;
    const years = Math.round(months / 12);
    const m10 = years % 10;
    const m100 = years % 100;
    if (m10 === 1 && m100 !== 11) return `${years} год`;
    if (m10 >= 2 && m10 <= 4 && (m100 < 12 || m100 > 14)) return `${years} года`;
    return `${years} лет`;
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

    const [targetMonths, setTargetMonths] = useState(naturalMonths);
    const [cushionEnabled, setCushionEnabled] = useState(true);

    const sliderMax = Math.min(240, Math.max(60, Math.ceil(naturalMonths * 2)));

    const effectiveSafe = cushionEnabled ? safeSavings : freeCashFlow;
    const required = goalPriceBase / targetMonths;

    const danger = getDangerLevel(required, effectiveSafe, freeCashFlow, cushionEnabled);
    const dangerColor = DANGER_COLOR[danger];

    const barFillPct = freeCashFlow > 0
        ? Math.min(100, (required / freeCashFlow) * 100)
        : 100;

    const safeMarkerPct = freeCashFlow > 0 && cushionEnabled
        ? Math.min(100, (effectiveSafe / freeCashFlow) * 100)
        : 100;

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
                <div className="modal-head">
                    <h2 id="sm-title">Прогноз накоплений</h2>
                    <button className="modal-close" type="button" onClick={onClose} aria-label="Закрыть">×</button>
                </div>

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
                        <span className="sm-danger-level" style={{ color: dangerColor }}>{DANGER_LABEL[danger]}</span>
                    </div>
                    <p className="sm-danger-hint">{DANGER_HINT[danger]}</p>
                    {freeCashFlow > 0 && (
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
                    )}
                </div>

                {/* Ключевые цифры */}
                <div className="sm-section">
                    <p className="sm-section-label">Расчёт</p>
                    <div className="sm-row sm-row--accent">
                        <span className="sm-label">Нужно откладывать</span>
                        <span className="sm-value" style={{ color: dangerColor }}>{formatMoney(required, base)}/мес</span>
                    </div>
                    <div className="sm-row">
                        <span className="sm-label">{cushionEnabled ? 'Безопасный порог' : 'Доступно (без учёта подушки)'}</span>
                        <span className="sm-value">{formatMoney(effectiveSafe, base)}/мес</span>
                    </div>
                    <div className="sm-row">
                        <span className="sm-label">Свободный остаток</span>
                        <span className="sm-value">{formatMoney(freeCashFlow, base)}/мес</span>
                    </div>
                </div>

                {/* Денежный поток */}
                <div className="sm-section">
                    <p className="sm-section-label">Денежный поток</p>
                    <div className="sm-row">
                        <span className="sm-label">Зарплата</span>
                        <span className="sm-value">{formatMoney(salaryBase, base)}/мес</span>
                    </div>
                    <div className="sm-row">
                        <span className="sm-label">Регулярные расходы</span>
                        <span className="sm-value">{formatMoney(monthlyExpenses, base)}/мес</span>
                    </div>
                </div>

                {/* Подушка безопасности */}
                <div className="sm-section">
                    <p className="sm-section-label">Подушка безопасности</p>
                    <div className="sm-row">
                        <span className="sm-label">Учитывать в расчёте</span>
                        <button
                            type="button"
                            role="switch"
                            aria-checked={cushionEnabled}
                            className={`sm-toggle${cushionEnabled ? ' sm-toggle--on' : ''}`}
                            onClick={() => setCushionEnabled((v) => !v)}
                            aria-label="Учитывать подушку безопасности в расчёте"
                        >
                            <span className="sm-toggle-thumb" />
                        </button>
                    </div>
                    {cushionEnabled && (
                        <>
                            <div className="sm-row">
                                <span className="sm-label">Размер подушки</span>
                                <span className="sm-value">{formatMoney(cushionBase, base)}</span>
                            </div>
                            <div className="sm-row">
                                <span className="sm-label">Покрытие расходов</span>
                                <span className="sm-value">{cushionMonthsLabel}</span>
                            </div>
                            <div className="sm-row">
                                <span className="sm-label">
                                    Оценка
                                    <span className="sm-hint"> (k = {Math.round(k * 100)}%)</span>
                                </span>
                                <span className="sm-badge" style={{ background: kColor(k) }}>
                                    {cushionStatusText(k)}
                                </span>
                            </div>
                        </>
                    )}
                    {!cushionEnabled && (
                        <div className="sm-row">
                            <span className="sm-label sm-label--muted">
                                Подушка исключена — весь остаток идёт на накопления
                            </span>
                        </div>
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