export function formatRateUpdateDate(unixSeconds: number): string {
    return new Intl.DateTimeFormat('ru-RU', {
        dateStyle: 'short',
        timeStyle: 'short',
    }).format(new Date(unixSeconds * 1000));
}