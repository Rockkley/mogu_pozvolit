// Build-time switch for the on-device ("offline") build.
//
// vite.config.ts defines __MP_OFFLINE__ as a boolean literal (true only for
// `vite build --mode android`), so in the regular server build every
// `if (IS_OFFLINE)` branch is dead code and gets removed by the bundler.
// Under the Node test runner the constant is simply undefined → false.
declare const __MP_OFFLINE__: boolean | undefined;

export const IS_OFFLINE: boolean =
    typeof __MP_OFFLINE__ !== 'undefined' && __MP_OFFLINE__ === true;
