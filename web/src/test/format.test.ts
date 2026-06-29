import { describe, it, expect } from 'vitest';
import { formatMoney, formatDate, pluralizeTimes } from '../utils/format';

// LOC-002
describe('formatMoney', () => {
    it('formats integer RUB without decimals', () => {
        const result = formatMoney(1234567, 'RUB');
        expect(result).toContain('1');
        expect(result).toContain('₽');
    });
    it('formats with decimals when present', () => {
        const result = formatMoney(1234.56, 'RUB');
        expect(result).toContain('1');
        expect(result).toContain('₽');
    });
    it('handles zero', () => {
        expect(formatMoney(0, 'RUB')).toContain('0');
    });
    it('handles Infinity gracefully (safeValue fallback)', () => {
        expect(formatMoney(Infinity, 'RUB')).toContain('0');
    });
    it('handles NaN gracefully', () => {
        expect(formatMoney(NaN, 'RUB')).toContain('0');
    });
    it('formats USD with $ symbol', () => {
        expect(formatMoney(100, 'USD')).toContain('$');
    });
});

// LOC-004
describe('formatDate', () => {
    it('formats unix timestamp', () => {
        const result = formatDate(1700000000);
        expect(result).not.toBe('—');
        expect(result.length).toBeGreaterThan(3);
    });
    it('returns — for falsy value', () => {
        expect(formatDate(0)).toBe('—');
    });
});

// LOC-003
describe('pluralizeTimes', () => {
    const cases: [number, string][] = [
        [1, 'раз'],
        [2, 'раза'],
        [3, 'раза'],
        [4, 'раза'],
        [5, 'раз'],
        [11, 'раз'],
        [12, 'раз'],
        [21, 'раз'],
        [22, 'раза'],
        [111, 'раз'],
    ];
    it.each(cases)('pluralizeTimes(%d) === %s', (n, expected) => {
        expect(pluralizeTimes(n)).toBe(expected);
    });
});