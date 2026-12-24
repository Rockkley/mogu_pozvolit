/** The one and only user of an on-device installation. Fixed, so the session can be built synchronously. */
export const LOCAL_USER_ID = '00000000-0000-4000-8000-000000000001';

/** Placeholder bearer token — never sent anywhere, the local "server" ignores it. */
export const LOCAL_TOKEN = 'local-device';

/** localStorage key holding the whole on-device database (a single JSON document). */
export const DB_STORAGE_KEY = 'mp_offline_db_v1';

/** Languages the UI ships with. Keep in sync with web/src/i18n and entity.SupportedLanguages. */
export const SUPPORTED_LANGUAGES = ['ru', 'en', 'fi', 'es'] as const;
export const DEFAULT_LANGUAGE = 'ru';
