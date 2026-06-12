import type { ExpenseTab } from '../../../types/api';
import { formatMoney } from '../../../utils/format';

interface SummaryFooterProps {
    oneTimeTotal: number;
    monthlyTotal: number;
    weeklyTotal: number;
    base: string;
    ratesDate?: string;
    label?: string;
    tab: ExpenseTab;
}

export function SummaryFooter({
                                  oneTimeTotal,
                                  monthlyTotal,
                                  weeklyTotal,
                                  base,
                                  ratesDate,
                                  label,
                                  tab,
                              }: SummaryFooterProps) {
    const ratesLine = ratesDate ? (
        <div className="calc-summary-rates">Курсы валют обновлены: {ratesDate}</div>
    ) : null;

    if (label) {
        return (
            <footer className="calc-summary">
                {oneTimeTotal > 0 && (
                    <div className="calc-summary-row">
                        <span className="calc-summary-label">{label} (разовые):</span>
                        <span className="calc-summary-value">{formatMoney(oneTimeTotal, base)}</span>
                    </div>
                )}
                {monthlyTotal > 0 && (
                    <div className="calc-summary-row">
                        <span className="calc-summary-label">{label} / мес:</span>
                        <span className="calc-summary-value">{formatMoney(monthlyTotal, base)}</span>
                    </div>
                )}
                {ratesLine}
            </footer>
        );
    }

    if (tab === 'one_time') {
        return (
            <footer className="calc-summary">
                <div className="calc-summary-row">
                    <span className="calc-summary-label">Итого разовые:</span>
                    <span className="calc-summary-value">{formatMoney(oneTimeTotal, base)}</span>
                </div>
                {ratesLine}
            </footer>
        );
    }

    if (tab === 'recurring') {
        return (
            <footer className="calc-summary">
                <div className="calc-summary-row">
                    <span className="calc-summary-label">В месяц:</span>
                    <span className="calc-summary-value">{formatMoney(monthlyTotal, base)}</span>
                </div>
                <div className="calc-summary-row">
                    <span className="calc-summary-label">В неделю:</span>
                    <span className="calc-summary-value">{formatMoney(weeklyTotal, base)}</span>
                </div>
                {ratesLine}
            </footer>
        );
    }

    return (
        <footer className="calc-summary">
            <div className="calc-summary-row">
                <span className="calc-summary-label">Разовые:</span>
                <span className="calc-summary-value">{formatMoney(oneTimeTotal, base)}</span>
            </div>
            <div className="calc-summary-row">
                <span className="calc-summary-label">Регулярные / мес:</span>
                <span className="calc-summary-value">{formatMoney(monthlyTotal, base)}</span>
            </div>
            {ratesLine}
        </footer>
    );
}