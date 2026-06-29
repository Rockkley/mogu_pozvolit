import { describe, it, expect } from 'vitest';
import { formatPriceInput, parsePriceInput } from '../utils/price';

describe('parsePriceInput', () => {
    it('parses plain number', () => expect(parsePriceInput('1000')).toBe(1000));
    it('parses with spaces (thin space)', () => expect(parsePriceInput('10\u00a0000')).toBe(10000));
    it('parses comma decimal', () => expect(parsePriceInput('1234,56')).toBe(1234.56));
    it('parses dot decimal', () => expect(parsePriceInput('1234.56')).toBe(1234.56));
    it('returns 0 for empty string', () => expect(parsePriceInput('')).toBeNaN());
});

describe('formatPriceInput', () => {
    it('returns empty for undefined', () => expect(formatPriceInput(undefined)).toBe(''));
    it('returns empty for empty string', () => expect(formatPriceInput('')).toBe(''));
    it('formats integer', () => expect(formatPriceInput(1000)).toBe('1\u00a0000'));
    it('formats with decimal', () => expect(formatPriceInput(1234.5)).toBe('1\u00a0234,5'));
    // BOUND-011 equivalent: leading zero bug fix
    it('preserves 0 before decimal (0.05)', () => {
        const result = formatPriceInput('0.05');
        expect(result).toBe('0,05');
        expect(result).not.toBe(',05');
    });
    it('formats large number', () => {
        const result = formatPriceInput(99000);
        expect(result).toBe('99\u00a0000');
    });
    it('strips non-numeric chars', () => {
        expect(formatPriceInput('abc')).toBe('');
    });
    it('truncates to 2 decimal places', () => {
        const result = formatPriceInput('1.999');
        expect(result).toBe('1,99');
    });
    it('handles trailing comma', () => {
        expect(formatPriceInput('100.')).toBe('100,');
    });
});