/** An error that maps 1:1 to an HTTP response of the server API (status + {error} body). */
export class HttpError extends Error {
    readonly status: number;

    constructor(status: number, message: string) {
        super(message);
        this.name = 'HttpError';
        this.status = status;
    }
}

/** Mirrors apperrors.ErrUnsupportedCurrency on the Go side. */
export class UnsupportedCurrencyError extends Error {
    constructor(detail: string) {
        super(`unsupported currency: ${detail}`);
        this.name = 'UnsupportedCurrencyError';
    }
}
