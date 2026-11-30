package com.rockkley.mogupozvolit.ui

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.rockkley.mogupozvolit.data.ApiClient
import com.rockkley.mogupozvolit.data.AppDataStore
import com.rockkley.mogupozvolit.data.AppRepository
import com.rockkley.mogupozvolit.data.model.AppConfig
import com.rockkley.mogupozvolit.data.model.AuthSession
import com.rockkley.mogupozvolit.data.model.CalculateResult
import com.rockkley.mogupozvolit.data.model.CurrencyResponse
import com.rockkley.mogupozvolit.data.model.Item
import com.rockkley.mogupozvolit.data.model.ItemPayload
import com.rockkley.mogupozvolit.data.model.TelegramAuthPayload
import com.rockkley.mogupozvolit.data.model.UnlinkTelegramPayload
import com.rockkley.mogupozvolit.data.model.UpdateUserPayload
import com.rockkley.mogupozvolit.data.model.UserProfile
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.async
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import retrofit2.HttpException

enum class AppScreen { SERVER_SETUP, AUTH, HOME, WISHES, EXPENSES, CALCULATOR, AUDIT, SETTINGS }

data class UiNotice(val text: String, val isError: Boolean = false)

data class AppUiState(
    val starting: Boolean = true,
    val serverOrigin: String = "",
    val screen: AppScreen = AppScreen.SERVER_SETUP,
    val session: AuthSession? = null,
    val profile: UserProfile? = null,
    val wishes: List<Item> = emptyList(),
    val expenses: List<Item> = emptyList(),
    val currencies: List<String> = listOf("USD", "EUR", "RUB"),
    val rates: Map<String, Double> = emptyMap(),
    val calculateResult: CalculateResult? = null,
    val defaultCurrency: String = "RUB",
    val displayCurrency: String = "RUB",
    val telegramConfig: AppConfig = AppConfig(),
    val loading: Boolean = false,
    val busy: Boolean = false,
    val notice: UiNotice? = null,
)

class AppViewModel(
    private val dataStore: AppDataStore,
    private val apiClient: ApiClient,
    private val repository: AppRepository,
) : ViewModel() {
    private val _state = MutableStateFlow(AppUiState())
    val state = _state.asStateFlow()

    init {
        viewModelScope.launch {
            val origin = dataStore.serverOrigin.first()
            val session = dataStore.session.first()
            val defaultCurrency = dataStore.defaultCurrency.first()
            apiClient.setToken(session?.token)
            _state.update {
                it.copy(
                    starting = false,
                    serverOrigin = origin,
                    session = session,
                    defaultCurrency = defaultCurrency,
                    screen = when {
                        origin.isBlank() -> AppScreen.SERVER_SETUP
                        session != null -> AppScreen.HOME
                        else -> AppScreen.AUTH
                    },
                )
            }
            if (origin.isNotBlank() && session != null) refreshDashboard()
            if (origin.isNotBlank()) loadConfig(origin)
        }
    }

    fun navigate(screen: AppScreen) {
        _state.update { it.copy(screen = screen, notice = null) }
        if (screen == AppScreen.SETTINGS) refreshProfile()
    }

    fun saveServerOrigin(raw: String) {
        viewModelScope.launch {
            try {
                val origin = AppRepository.normalizeOrigin(raw)
                val oldOrigin = _state.value.serverOrigin
                if (oldOrigin.isNotBlank() && oldOrigin != origin && _state.value.session != null) {
                    dataStore.clearSession()
                    apiClient.setToken(null)
                    _state.update { it.copy(session = null, profile = null, wishes = emptyList(), expenses = emptyList()) }
                }
                dataStore.saveServerOrigin(origin)
                _state.update {
                    it.copy(
                        serverOrigin = origin,
                        screen = if (it.session == null) AppScreen.AUTH else AppScreen.HOME,
                        notice = null,
                    )
                }
                loadConfig(origin)
            } catch (error: Throwable) {
                showNotice(error.message ?: "Проверьте адрес сервера", true)
            }
        }
    }

    fun login(email: String, password: String) = launchBusy {
        val origin = requireOrigin()
        val response = repository.login(origin, email, password)
        acceptSession(response.toSession())
    }

    fun register(nickname: String, email: String, password: String) = launchBusy {
        repository.register(requireOrigin(), nickname, email, password)
        _state.update { it.copy(notice = UiNotice("Аккаунт создан. Теперь войдите.")) }
    }

    fun resetPassword(email: String) = launchBusy {
        repository.resetPassword(requireOrigin(), email)
        _state.update { it.copy(notice = UiNotice("Если аккаунт с таким email существует, письмо уже отправлено.")) }
    }

    fun telegramLogin(payload: TelegramAuthPayload) = launchBusy {
        acceptSession(repository.telegramLogin(requireOrigin(), payload).toSession())
    }

    fun linkTelegram(payload: TelegramAuthPayload) = launchBusy {
        val session = requireSession()
        repository.linkTelegram(requireOrigin(), session.userId, payload)
        refreshProfile()
        showNotice("Telegram подключён")
    }

    fun unlinkTelegram(email: String? = null, password: String? = null) = launchBusy {
        val session = requireSession()
        repository.unlinkTelegram(
            requireOrigin(),
            session.userId,
            UnlinkTelegramPayload(email?.trim()?.takeIf(String::isNotBlank), password?.takeIf(String::isNotBlank)),
        )
        refreshProfile()
        showNotice("Telegram отключён")
    }

    fun logout() {
        viewModelScope.launch {
            val snapshot = _state.value
            runCatching { snapshot.session?.let { repository.logout(snapshot.serverOrigin) } }
            dataStore.clearSession()
            apiClient.setToken(null)
            _state.update {
                it.copy(
                    session = null,
                    profile = null,
                    wishes = emptyList(),
                    expenses = emptyList(),
                    calculateResult = null,
                    screen = AppScreen.AUTH,
                    busy = false,
                    notice = null,
                )
            }
        }
    }

    fun refresh() {
        viewModelScope.launch { refreshDashboard() }
    }

    private suspend fun refreshDashboard() {
        val snapshot = _state.value
        val session = snapshot.session ?: return
        if (snapshot.serverOrigin.isBlank()) return
        _state.update { it.copy(loading = true) }
        try {
            val profileResult = runCatching { repository.profile(snapshot.serverOrigin, session.userId) }.getOrNull()
            val base = profileResult?.displayCurrency?.takeIf(String::isNotBlank)
                ?: snapshot.displayCurrency.ifBlank { "RUB" }
            val data = coroutineScope {
                val currency = async { runCatching { repository.currencies(snapshot.serverOrigin, base) }.getOrNull() }
                val wishes = async { repository.wishes(snapshot.serverOrigin, session.userId, base) }
                val expenses = async { repository.expenses(snapshot.serverOrigin, session.userId, base) }
                Triple(currency.await(), wishes.await(), expenses.await())
            }
            val calc = if (data.second.isNotEmpty() && data.third.isNotEmpty()) {
                runCatching { repository.calculate(snapshot.serverOrigin, session.userId, base, "all") }.getOrNull()
            } else null
            val currencyResponse = data.first ?: CurrencyResponse(base = base)
            val nextProfile = profileResult
            _state.update { current ->
                val selectedWish = nextProfile?.activeWishId
                    ?.takeIf { id -> data.second.any { it.id == id } }
                    ?: data.second.firstOrNull()?.id.orEmpty()
                val selectedExpense = nextProfile?.favoriteExpenseId
                    ?.takeIf { id -> data.third.any { it.id == id } }.orEmpty()
                current.copy(
                    wishes = data.second,
                    expenses = data.third,
                    currencies = currencyResponse.currencies.sortedWith(
                        compareBy<String> { listOf("USD", "EUR", "RUB").indexOf(it).let { index -> if (index < 0) 3 else index } }
                            .thenBy { it },
                    ).ifEmpty { listOf("USD", "EUR", "RUB") },
                    rates = currencyResponse.rates,
                    calculateResult = calc,
                    displayCurrency = base,
                    profile = nextProfile?.copy(
                        activeWishId = selectedWish.ifBlank { null },
                        favoriteExpenseId = selectedExpense.ifBlank { null },
                    ),
                    loading = false,
                )
            }
        } catch (error: CancellationException) {
            _state.update { it.copy(loading = false) }
            throw error
        } catch (error: Exception) {
            _state.update { it.copy(loading = false) }
            reportError(error)
        }
    }

    private fun refreshProfile() {
        viewModelScope.launch {
            val snapshot = _state.value
            val session = snapshot.session ?: return@launch
            runCatching { repository.profile(snapshot.serverOrigin, session.userId) }
                .onSuccess { profile -> _state.update { it.copy(profile = profile) } }
                .onFailure(::reportError)
        }
    }

    fun loadCalculator(tab: String) {
        viewModelScope.launch {
            val snapshot = _state.value
            val session = snapshot.session ?: return@launch
            _state.update { it.copy(loading = true) }
            runCatching {
                repository.calculate(snapshot.serverOrigin, session.userId, snapshot.displayCurrency, tab)
            }.onSuccess { result -> _state.update { it.copy(calculateResult = result, loading = false) } }
                .onFailure { error -> _state.update { it.copy(loading = false) }; reportError(error) }
        }
    }

    fun saveItem(collection: String, item: Item?, payload: ItemPayload) = launchBusy {
        val session = requireSession()
        val origin = requireOrigin()
        val oldId = item?.id
        if (oldId != null) repository.deleteItem(origin, session.userId, collection, oldId)
        val created = repository.addItem(origin, session.userId, collection, payload)
        if (oldId != null) {
            val profile = _state.value.profile
            val patch = when {
                collection == "wishes" && profile?.activeWishId == oldId -> UpdateUserPayload(activeWishId = created.id)
                collection == "expenses" && profile?.favoriteExpenseId == oldId -> UpdateUserPayload(favoriteExpenseId = created.id)
                else -> null
            }
            if (patch != null) repository.updateProfile(origin, session.userId, patch)
        }
        refreshDashboard()
        showNotice(if (item == null) "Запись добавлена" else "Запись обновлена")
    }

    fun deleteItem(collection: String, item: Item) = launchBusy {
        val session = requireSession()
        val profile = _state.value.profile
        repository.deleteItem(requireOrigin(), session.userId, collection, item.id)
        val patch = when {
            collection == "wishes" && profile?.activeWishId == item.id -> UpdateUserPayload(activeWishId = "")
            collection == "expenses" && profile?.favoriteExpenseId == item.id -> UpdateUserPayload(favoriteExpenseId = "")
            else -> null
        }
        if (patch != null) repository.updateProfile(requireOrigin(), session.userId, patch)
        refreshDashboard()
        showNotice("Запись удалена")
    }

    fun addAuditItems(items: List<ItemPayload>, onComplete: (Boolean) -> Unit = {}) {
        viewModelScope.launch {
            val session = _state.value.session
            if (session == null) {
                showNotice("Сначала войдите в аккаунт", true)
                onComplete(false)
                return@launch
            }
            _state.update { it.copy(busy = true, notice = null) }
            var saved = 0
            var failures = 0
            var existingItems = _state.value.expenses.toMutableList()
            try {
                items.forEach { payload ->
                    try {
                        val existing = existingItems.firstOrNull {
                            it.expenseKind == "recurring" && it.title.trim().equals(payload.title.trim(), ignoreCase = true)
                        }
                        if (existing != null && existing.price == payload.price && existing.currency == payload.currency &&
                            existing.category == payload.category.orEmpty() && existing.period == payload.period.orEmpty() &&
                            existing.periodDays == (payload.periodDays ?: 0)
                        ) {
                            saved++
                            return@forEach
                        }
                        if (existing != null) {
                            repository.deleteItem(requireOrigin(), session.userId, "expenses", existing.id)
                            existingItems.removeAll { it.id == existing.id }
                        }
                        val created = repository.addItem(requireOrigin(), session.userId, "expenses", payload)
                        if (existing != null && existing.id == _state.value.profile?.favoriteExpenseId) {
                            repository.updateProfile(requireOrigin(), session.userId, UpdateUserPayload(favoriteExpenseId = created.id))
                        }
                        existingItems.add(
                            Item(
                                id = created.id,
                                title = payload.title,
                                price = payload.price,
                                currency = payload.currency,
                                expenseKind = payload.expenseKind.orEmpty(),
                                category = payload.category.orEmpty(),
                                period = payload.period.orEmpty(),
                                periodDays = payload.periodDays ?: 0,
                                source = payload.source.orEmpty(),
                            ),
                        )
                        saved++
                    } catch (error: CancellationException) {
                        throw error
                    } catch (_: Exception) {
                        failures++
                    }
                }
                refreshDashboard()
                showNotice(if (failures == 0) "Сохранено расходов: $saved" else "Сохранено: $saved. Не удалось обработать: $failures", failures > 0)
                onComplete(failures == 0)
            } catch (error: CancellationException) {
                throw error
            } catch (error: Exception) {
                reportError(error)
                onComplete(false)
            } finally {
                _state.update { it.copy(busy = false) }
            }
        }
    }

    fun selectWish(id: String) = selectItem("wish", id)
    fun selectExpense(id: String) = selectItem("expense", id)

    private fun selectItem(kind: String, id: String) = launchBusy {
        val session = requireSession()
        val patch = if (kind == "wish") UpdateUserPayload(activeWishId = id) else UpdateUserPayload(favoriteExpenseId = id)
        repository.updateProfile(requireOrigin(), session.userId, patch)
        _state.update { current ->
            val profile = current.profile?.let {
                if (kind == "wish") it.copy(activeWishId = id.ifBlank { null })
                else it.copy(favoriteExpenseId = id.ifBlank { null })
            }
            current.copy(profile = profile)
        }
        showNotice(if (kind == "wish") "Цель выбрана" else "Любимая трата выбрана")
    }

    fun saveProfile(nickname: String, displayCurrency: String, defaultCurrency: String) = launchBusy {
        val session = requireSession()
        val profile = _state.value.profile
        val patch = UpdateUserPayload(
            nickname = nickname.trim().takeIf { it.isNotBlank() && it != profile?.nickname },
            displayCurrency = displayCurrency.takeIf { it != profile?.displayCurrency },
        )
        if (patch.nickname != null || patch.displayCurrency != null) {
            repository.updateProfile(requireOrigin(), session.userId, patch)
        }
        dataStore.saveDefaultCurrency(defaultCurrency)
        _state.update { current ->
            current.copy(
                defaultCurrency = defaultCurrency,
                displayCurrency = displayCurrency,
                session = current.session?.copy(nickname = nickname.trim()),
                profile = current.profile?.copy(nickname = nickname.trim(), displayCurrency = displayCurrency),
            )
        }
        _state.value.session?.let { dataStore.saveSession(it) }
        refreshDashboard()
        showNotice("Настройки сохранены")
    }

    fun saveFinance(salary: Double, salaryCurrency: String, cushion: Double, cushionCurrency: String) = launchBusy {
        val session = requireSession()
        repository.updateProfile(
            requireOrigin(),
            session.userId,
            UpdateUserPayload(salary = salary, salaryCurrency = salaryCurrency, cushion = cushion, cushionCurrency = cushionCurrency),
        )
        _state.update { current ->
            current.copy(profile = current.profile?.copy(
                salary = salary,
                salaryCurrency = salaryCurrency,
                cushion = cushion,
                cushionCurrency = cushionCurrency,
            ))
        }
        showNotice("Финансы сохранены")
    }

    fun changePassword(oldPassword: String, newPassword: String) = launchBusy {
        val session = requireSession()
        repository.changePassword(requireOrigin(), session.userId, oldPassword, newPassword)
        showNotice("Пароль успешно изменён")
    }

    fun setDefaultCurrency(currency: String) {
        viewModelScope.launch {
            dataStore.saveDefaultCurrency(currency)
            _state.update { it.copy(defaultCurrency = currency) }
        }
    }

    fun consumeNotice() = _state.update { it.copy(notice = null) }

    fun notify(text: String, isError: Boolean = false) = showNotice(text, isError)

    private suspend fun acceptSession(session: AuthSession) {
        apiClient.setToken(session.token)
        dataStore.saveSession(session)
        _state.update { it.copy(session = session, screen = AppScreen.HOME, busy = false, notice = null) }
        refreshDashboard()
        loadConfig(_state.value.serverOrigin)
    }

    private suspend fun loadConfig(origin: String) {
        if (origin.isBlank()) return
        runCatching { repository.config(origin) }
            .onSuccess { config -> _state.update { it.copy(telegramConfig = config) } }
    }

    private fun launchBusy(action: suspend () -> Unit) {
        viewModelScope.launch {
            _state.update { it.copy(busy = true, notice = null) }
            try {
                action()
            } catch (error: CancellationException) {
                throw error
            } catch (error: Exception) {
                reportError(error)
            } finally {
                _state.update { it.copy(busy = false) }
            }
        }
    }

    private fun reportError(error: Throwable) {
        if (error is HttpException && error.code() == 401 && _state.value.session != null) {
            viewModelScope.launch {
                dataStore.clearSession()
                apiClient.setToken(null)
                _state.update {
                    it.copy(session = null, screen = AppScreen.AUTH, profile = null, wishes = emptyList(), expenses = emptyList())
                }
                showNotice("Сессия истекла. Войдите снова.", true)
            }
        } else {
            showNotice(AppRepository.errorMessage(error), true)
        }
    }

    private fun showNotice(text: String, isError: Boolean = false) {
        _state.update { it.copy(notice = UiNotice(text, isError)) }
    }

    private fun requireOrigin(): String = _state.value.serverOrigin.ifBlank { error("Сначала укажите адрес сервера") }
    private fun requireSession(): AuthSession = _state.value.session ?: error("Сначала войдите в аккаунт")
}
