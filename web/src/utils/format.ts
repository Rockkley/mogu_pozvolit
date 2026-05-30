export const formatMoney = (value: number, currency: string): string => {
    const safeValue = Number.isFinite(value) ? value : 0;
    return new Intl.NumberFormat('ru-RU', {
        style: 'currency',
        currency: currency || 'RUB',
        maximumFractionDigits: safeValue % 1 === 0 ? 0 : 2,
    }).format(safeValue);
};

export const formatDate = (timestampSeconds: number): string => {
    if (!timestampSeconds) return '—';
    return new Intl.DateTimeFormat('ru-RU', {
        day: '2-digit',
        month: 'short',
        year: 'numeric',
    }).format(new Date(timestampSeconds * 1000));
};

export const pluralizeTimes = (count: number): string => {
    const mod10 = count % 10;
    const mod100 = count % 100;
    if (mod10 === 1 && mod100 !== 11) return 'раз';
    if (mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14)) return 'раза';
    return 'раз';
};
