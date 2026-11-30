# Android

Нативный клиент на Kotlin и Jetpack Compose. Он использует существующий API приложения и не содержит адрес сервера: при первом запуске нужно ввести HTTPS-домен сайта.

## Сборка

Нужны JDK 17, Android SDK 36 и Gradle 8.13. Из корня репозитория:

```shell
gradle --no-daemon -p android :app:assembleDebug
```

Debug APK появится в `android/app/build/outputs/apk/debug/app-debug.apk`. Workflow GitHub Actions также собирает APK при изменениях Android-проекта в ветке `feature/android-app` и сохраняет его как артефакт.

Для локальной отладки разрешён HTTP только для `localhost`, `127.0.0.1` и `10.0.2.2` (адрес хоста на Android Emulator). Обычные подключения требуют HTTPS.
