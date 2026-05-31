import type { CalculateResult, Equivalent } from '../../types/api';
import { formatMoney } from '../../utils/format';

interface CalculatorScreenProps {
    data: CalculateResult | null;
    index: number;
    onIndexChange: (index: number) => void;
    onBack: () => void;
}

export function CalculatorScreen({ data, index, onIndexChange, onBack }: CalculatorScreenProps) {
    const wishes = data?.wishes ?? [];
    const safeIndex = wishes.length ? Math.min(Math.max(index, 0), wishes.length - 1) : 0;
    const current = wishes[safeIndex];
    const equivalents = current?.equivalents.filter((equivalent) => equivalent.count > 0) ?? [];
    const best = equivalents.find((equivalent) => equivalent.is_best) ?? equivalents[0];

    return (
        <main className="screen calc-screen">
            <header className="screen-top calc-top">
                <span className="dot dot-purple" />
                <h1>РАСЧЁТ</h1>
                <button className="dot dot-back" type="button" aria-label="Назад" onClick={onBack} />
            </header>

            {!current ? (
                <div className="list-empty">
                    <div className="list-empty-icon">🧮</div>
                    <p>Добавьте хотя бы одну цель и одну трату, чтобы увидеть расчёт.</p>
                </div>
            ) : (
                <div className="calc-content">
                    <section className="calc-wish-nav" aria-label="Переключение целей">
                        <div className="calc-wish-names">
                            {wishes.map((wish, wishIndex) => (
                                <span className="calc-wish-entry" key={`${wish.wish_title}-${wish.wish_created_at}`}>
                  <button
                      className={wishIndex === safeIndex ? 'calc-wish-current' : 'calc-wish-dimmed'}
                      type="button"
                      onClick={() => onIndexChange(wishIndex)}
                      aria-current={wishIndex === safeIndex ? 'true' : undefined}
                  >
                    {wish.wish_title}
                  </button>
                                    {wishIndex < wishes.length - 1 ? <span className="calc-slash"> / </span> : null}
                </span>
                            ))}
                        </div>
                    </section>

                    <section className="calc-or-block" aria-label="Переключение текущей цели">
                        <div className="calc-arrows">
                            <button className="arrow-btn" type="button" disabled={safeIndex <= 0} onClick={() => onIndexChange(safeIndex - 1)} aria-label="Предыдущая цель">←</button>
                            <span className="or-badge" >или</span>
                            <button className="arrow-btn" type="button" disabled={safeIndex >= wishes.length - 1} onClick={() => onIndexChange(safeIndex + 1)} aria-label="Следующая цель">→</button>
                        </div>
                    </section>

                    <section className="calc-result-block" aria-live="polite">
                        {best ? <BestEquivalent equivalent={best} /> : <div className="calc-no-expense">Нет данных по тратам</div>}
                    </section>

                    {equivalents.length > 1 ? <EquivalentList equivalents={equivalents} /> : null}
                </div>
            )}
        </main>
    );
}

function BestEquivalent({ equivalent }: { equivalent: Equivalent }) {
    return (
        <>
            <div className="calc-count">{equivalent.count.toLocaleString('ru-RU')}</div>
            <div className="calc-expense-name">{equivalent.expense_title}</div>
        </>
    );
}

function EquivalentList({ equivalents }: { equivalents: Equivalent[] }) {
    return (
        <section className="calc-all" aria-label="Все варианты">
            <h2 className="calc-all-title">Все варианты</h2>
            {equivalents.map((equivalent) => (
                <article className="calc-equiv-row" key={`${equivalent.expense_title}-${equivalent.expense_created_at}`}>
                    <strong className={`calc-equiv-count ${equivalent.is_best ? 'best' : ''}`}>{equivalent.count.toLocaleString('ru-RU')}</strong>
                    <span className="calc-equiv-name">{equivalent.expense_title}</span>
                    <small className="calc-equiv-price">{formatMoney(equivalent.expense_price, equivalent.expense_currency)}</small>
                </article>
            ))}
        </section>
    );
}
