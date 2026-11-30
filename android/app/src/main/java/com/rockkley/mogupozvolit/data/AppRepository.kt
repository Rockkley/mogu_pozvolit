package com.rockkley.mogupozvolit.data

import android.net.Uri
import com.rockkley.mogupozvolit.BuildConfig
import com.rockkley.mogupozvolit.data.model.AppConfig
import com.rockkley.mogupozvolit.data.model.ApiErrorBody
import com.rockkley.mogupozvolit.data.model.AuthResponse
import com.rockkley.mogupozvolit.data.model.CalculateResult
import com.rockkley.mogupozvolit.data.model.ChangePasswordPayload
import com.rockkley.mogupozvolit.data.model.CurrencyResponse
import com.rockkley.mogupozvolit.data.model.Item
import com.rockkley.mogupozvolit.data.model.ItemPayload
import com.rockkley.mogupozvolit.data.model.ListResponse
import com.rockkley.mogupozvolit.data.model.LoginPayload
import com.rockkley.mogupozvolit.data.model.RegisterPayload
import com.rockkley.mogupozvolit.data.model.RegisterResponse
import com.rockkley.mogupozvolit.data.model.ResetPasswordPayload
import com.rockkley.mogupozvolit.data.model.TelegramAuthPayload
import com.rockkley.mogupozvolit.data.model.UnlinkTelegramPayload
import com.rockkley.mogupozvolit.data.model.UpdateUserPayload
import com.rockkley.mogupozvolit.data.model.UserProfile
import java.io.IOException
import retrofit2.HttpException
import okhttp3.HttpUrl
import okhttp3.HttpUrl.Companion.toHttpUrlOrNull

class AppRepository(private val api: ApiService) {
    suspend fun config(origin: String): AppConfig = api.config(endpoint(origin, "/api/config"))

    suspend fun currencies(origin: String, base: String): CurrencyResponse =
        api.currencies(url(origin, "/api/currencies", "base" to base))

    suspend fun login(origin: String, email: String, password: String): AuthResponse =
        api.login(endpoint(origin, "/api/login"), LoginPayload(email.trim(), password))

    suspend fun register(origin: String, nickname: String, email: String, password: String): RegisterResponse =
        api.register(endpoint(origin, "/api/register"), RegisterPayload(nickname.trim(), email.trim(), password))

    suspend fun resetPassword(origin: String, email: String) =
        api.resetPassword(endpoint(origin, "/api/password/reset"), ResetPasswordPayload(email.trim()))

    suspend fun telegramLogin(origin: String, payload: TelegramAuthPayload): AuthResponse =
        api.telegramLogin(endpoint(origin, "/api/auth/telegram"), payload)

    suspend fun logout(origin: String) = api.logout(endpoint(origin, "/api/logout"))

    suspend fun profile(origin: String, userId: String): UserProfile =
        api.profile(endpoint(origin, "/api/users/${pathSegment(userId)}/"))

    suspend fun updateProfile(origin: String, userId: String, payload: UpdateUserPayload) =
        api.updateProfile(endpoint(origin, "/api/users/${pathSegment(userId)}/"), payload)

    suspend fun changePassword(origin: String, userId: String, oldPassword: String, newPassword: String) =
        api.changePassword(
            endpoint(origin, "/api/users/${pathSegment(userId)}/password"),
            ChangePasswordPayload(oldPassword, newPassword),
        )

    suspend fun linkTelegram(origin: String, userId: String, payload: TelegramAuthPayload) =
        api.linkTelegram(endpoint(origin, "/api/users/${pathSegment(userId)}/telegram"), payload)

    suspend fun unlinkTelegram(origin: String, userId: String, payload: UnlinkTelegramPayload) =
        api.unlinkTelegram(endpoint(origin, "/api/users/${pathSegment(userId)}/telegram"), payload)

    suspend fun wishes(origin: String, userId: String, base: String): List<Item> =
        list(origin, userId, "wishes", base).items

    suspend fun expenses(origin: String, userId: String, base: String): List<Item> =
        list(origin, userId, "expenses", base).items

    suspend fun calculate(origin: String, userId: String, base: String, tab: String): CalculateResult =
        api.calculate(url(
            origin,
            "/api/users/${pathSegment(userId)}/calculate",
            "pageSize" to "200",
            "base" to base,
            "tab" to tab,
        ))

    suspend fun addItem(origin: String, userId: String, collection: String, payload: ItemPayload) =
        api.addItem(endpoint(origin, "/api/users/${pathSegment(userId)}/$collection"), payload)

    suspend fun deleteItem(origin: String, userId: String, collection: String, itemId: String) =
        api.deleteItem(endpoint(origin, "/api/users/${pathSegment(userId)}/$collection/${pathSegment(itemId)}"))

    private suspend fun list(origin: String, userId: String, kind: String, base: String): ListResponse<Item> =
        api.listItems(url(
            origin,
            "/api/users/${pathSegment(userId)}/$kind",
            "pageSize" to "200",
            "sort" to "date",
            "dir" to "desc",
            "base" to base,
        ))

    companion object {
        fun normalizeOrigin(raw: String): String {
            val candidate = raw.trim().trimEnd('/')
            require(candidate.isNotBlank()) { "Введите адрес сервера" }
            val parsed = candidate.toHttpUrlOrNull() ?: throw IllegalArgumentException("Проверьте адрес сервера")
            require(parsed.username.isEmpty() && parsed.password.isEmpty()) { "Адрес должен содержать только домен" }
            require(parsed.encodedPath == "/" && parsed.query == null && parsed.fragment == null) {
                "Введите только домен, без пути и параметров"
            }
            val localHost = parsed.host == "localhost" || parsed.host == "127.0.0.1" || parsed.host == "10.0.2.2"
            require(parsed.isHttps || (BuildConfig.DEBUG && localHost && parsed.scheme == "http")) {
                "Для подключения используйте HTTPS"
            }
            return parsed.newBuilder().encodedPath("/").query(null).fragment(null).build().toString().trimEnd('/')
        }

        fun errorMessage(error: Throwable): String {
            if (error is HttpException) {
                val body = runCatching { error.response()?.errorBody()?.string().orEmpty() }.getOrDefault("")
                val parsed = runCatching { AppJson.decodeFromString<ApiErrorBody>(body) }
                    .getOrNull()
                return parsed?.error?.takeIf(String::isNotBlank)
                    ?: parsed?.message?.takeIf(String::isNotBlank)
                    ?: when (error.code()) {
                        401 -> "Сессия истекла. Войдите снова."
                        403 -> "Недостаточно прав для этого действия"
                        else -> "Ошибка сервера (${error.code()})"
                    }
            }
            if (error is IOException) return "Нет соединения с сервером"
            return error.message?.takeIf(String::isNotBlank) ?: "Не удалось выполнить запрос"
        }

        private fun endpoint(origin: String, path: String): String =
            origin.trimEnd('/') + path

        private fun url(origin: String, path: String, vararg query: Pair<String, String>): String {
            val parsed: HttpUrl = normalizeOrigin(origin).toHttpUrlOrNull()
                ?: throw IllegalArgumentException("Проверьте адрес сервера")
            val builder = parsed.newBuilder().encodedPath(path)
            query.forEach { (name, value) -> builder.addQueryParameter(name, value) }
            return builder.build().toString()
        }

        private fun pathSegment(value: String): String = Uri.encode(value)
    }
}
