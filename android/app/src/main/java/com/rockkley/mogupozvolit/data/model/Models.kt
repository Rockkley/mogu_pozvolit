package com.rockkley.mogupozvolit.data.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class AuthSession(
    val token: String,
    val userId: String,
    val nickname: String,
    val email: String = "",
)

@Serializable
data class AuthResponse(
    val token: String,
    @SerialName("user_id") val userId: String,
    val nickname: String = "",
    val email: String = "",
) {
    fun toSession() = AuthSession(token, userId, nickname, email)
}

@Serializable
data class LoginPayload(val email: String, val password: String)
@Serializable
data class RegisterPayload(val nickname: String, val email: String, val password: String)
@Serializable
data class ResetPasswordPayload(val email: String)
@Serializable
data class RegisterResponse(val id: String)
@Serializable
data class TelegramAuthPayload(
    val id: Long,
    @SerialName("first_name") val firstName: String,
    @SerialName("last_name") val lastName: String? = null,
    val username: String? = null,
    @SerialName("photo_url") val photoUrl: String? = null,
    @SerialName("auth_date") val authDate: Long,
    val hash: String,
)

@Serializable
data class AppConfig(
    @SerialName("telegram_bot_username") val telegramBotUsername: String = "",
    @SerialName("telegram_bot_id") val telegramBotId: String = "",
)

@Serializable
data class UserProfile(
    val id: String,
    val nickname: String = "",
    val email: String = "",
    val salary: Double = 0.0,
    @SerialName("salary_currency") val salaryCurrency: String = "RUB",
    val cushion: Double = 0.0,
    @SerialName("cushion_currency") val cushionCurrency: String = "RUB",
    @SerialName("favorite_expense_id") val favoriteExpenseId: String? = null,
    @SerialName("active_wish_id") val activeWishId: String? = null,
    @SerialName("display_currency") val displayCurrency: String = "RUB",
    @SerialName("has_telegram") val hasTelegram: Boolean = false,
    @SerialName("telegram_username") val telegramUsername: String? = null,
    @SerialName("has_password") val hasPassword: Boolean = true,
)

@Serializable
data class Item(
    val id: String,
    val title: String,
    val price: Double,
    val currency: String,
    @SerialName("created_at") val createdAt: Long = 0,
    @SerialName("price_base") val priceBase: Double = 0.0,
    @SerialName("expense_kind") val expenseKind: String = "",
    val category: String = "",
    val period: String = "",
    @SerialName("period_days") val periodDays: Int = 0,
    val source: String = "",
)

@Serializable
data class ItemPayload(
    val title: String,
    val price: Double,
    val currency: String,
    @SerialName("expense_kind") val expenseKind: String? = null,
    val category: String? = null,
    val period: String? = null,
    @SerialName("period_days") val periodDays: Int? = null,
    val source: String? = null,
)

@Serializable
data class IdResponse(val id: String)

@Serializable
data class ListResponse<T>(
    val items: List<T> = emptyList(),
    val page: Int = 1,
    @SerialName("page_size") val pageSize: Int = 0,
    val total: Int = 0,
    @SerialName("has_next") val hasNext: Boolean = false,
)

@Serializable
data class CurrencyResponse(
    val base: String = "RUB",
    val currencies: List<String> = listOf("RUB", "USD", "EUR"),
    val rates: Map<String, Double> = emptyMap(),
)

@Serializable
data class Equivalent(
    @SerialName("expense_title") val expenseTitle: String,
    @SerialName("expense_price") val expensePrice: Double,
    @SerialName("expense_currency") val expenseCurrency: String,
    @SerialName("expense_price_base") val expensePriceBase: Double,
    @SerialName("expense_created_at") val expenseCreatedAt: Long = 0,
    @SerialName("expense_kind") val expenseKind: String = "",
    val category: String = "",
    val period: String = "",
    @SerialName("period_days") val periodDays: Int = 0,
    val count: Long = 0L,
    @SerialName("is_best") val isBest: Boolean = false,
)

@Serializable
data class WishEquivalent(
    @SerialName("wish_title") val wishTitle: String,
    @SerialName("wish_price") val wishPrice: Double,
    @SerialName("wish_currency") val wishCurrency: String,
    @SerialName("wish_price_base") val wishPriceBase: Double,
    @SerialName("wish_created_at") val wishCreatedAt: Long = 0,
    val equivalents: List<Equivalent> = emptyList(),
)

@Serializable
data class ExpenseSummary(
    @SerialName("total_base") val totalBase: Double = 0.0,
    @SerialName("total_monthly") val totalMonthly: Double = 0.0,
    @SerialName("total_weekly") val totalWeekly: Double = 0.0,
    @SerialName("base_currency") val baseCurrency: String = "RUB",
)

@Serializable
data class CalculateResult(
    @SerialName("base_currency") val baseCurrency: String = "RUB",
    @SerialName("rates_updated_at") val ratesUpdatedAt: Long = 0,
    val tab: String = "all",
    val wishes: List<WishEquivalent> = emptyList(),
    val page: Int = 1,
    @SerialName("page_size") val pageSize: Int = 0,
    @SerialName("total_wishes") val totalWishes: Int = 0,
    @SerialName("has_next") val hasNext: Boolean = false,
    val summary: ExpenseSummary = ExpenseSummary(),
)

@Serializable
data class UpdateUserPayload(
    val nickname: String? = null,
    val email: String? = null,
    val salary: Double? = null,
    @SerialName("salary_currency") val salaryCurrency: String? = null,
    val cushion: Double? = null,
    @SerialName("cushion_currency") val cushionCurrency: String? = null,
    @SerialName("favorite_expense_id") val favoriteExpenseId: String? = null,
    @SerialName("active_wish_id") val activeWishId: String? = null,
    @SerialName("display_currency") val displayCurrency: String? = null,
)

@Serializable
data class ChangePasswordPayload(
    @SerialName("old_password") val oldPassword: String,
    @SerialName("new_password") val newPassword: String,
)

@Serializable
data class UnlinkTelegramPayload(
    val email: String? = null,
    val password: String? = null,
)

@Serializable
data class ApiErrorBody(val error: String? = null, val message: String? = null)
