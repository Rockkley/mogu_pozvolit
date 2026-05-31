/**
 * Parses a display string like "10 000,50" or "10000.50" → 10000.5
 */
export const parsePriceInput = (value: string): number =>
    Number(value.replace(/\s|\u00a0/g, '').replace(',', '.'));

/**
 * Formats a raw price value for display:
 *   1234.5  → "1 234,5"
 *   0.05    → "0,05"   (leading zero preserved — fixed bug from original)
 *   ""      → ""
 *
 * Use as a controlled-input formatter: call on every onChange.
 */
export const formatPriceInput = (value: string | number | undefined): string => {
    if (value === undefined || value === '') return '';

    const raw = String(value)
        .replace(/\s|\u00a0/g, '')
        .replace(/[^\d.,]/g, '')
        .replace(',', '.');

    if (!raw) return '';

    const dotIndex = raw.indexOf('.');
    const integerPart = dotIndex >= 0 ? raw.slice(0, dotIndex) : raw;
    const rawFraction = dotIndex >= 0 ? raw.slice(dotIndex + 1) : '';

    // BUG FIX: preserve "0" when integer part is exactly zero.
    // Original: `.replace(/^0+(?=\d)/, '')` deleted the sole "0" in "0.05" → ",05".
    const normalizedInteger =
        integerPart === '0' || integerPart === ''
            ? integerPart
            : integerPart.replace(/^0+(?=\d)/, '');

    const formattedInteger = normalizedInteger.replace(/\B(?=(\d{3})+(?!\d))/g, '\u00a0');
    const fraction = rawFraction.slice(0, 2);

    if (raw.endsWith('.') && fraction === '') return `${formattedInteger || '0'},`;
    return fraction ? `${formattedInteger || '0'},${fraction}` : formattedInteger;
};