package com.rockkley.mogupozvolit.ui.screens

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Logout
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.rockkley.mogupozvolit.ui.AppScreen
import com.rockkley.mogupozvolit.ui.AppUiState
import com.rockkley.mogupozvolit.ui.AppViewModel
import com.rockkley.mogupozvolit.ui.theme.Ink
import com.rockkley.mogupozvolit.ui.theme.Muted
import com.rockkley.mogupozvolit.ui.theme.Orange
import com.rockkley.mogupozvolit.ui.theme.Red
import com.rockkley.mogupozvolit.ui.theme.Surface

@Composable
fun SettingsScreen(
    state: AppUiState,
    viewModel: AppViewModel,
    onTelegramLink: () -> Unit,
) {
    val profile = state.profile
    var nickname by rememberSaveable(profile?.id) { mutableStateOf(profile?.nickname.orEmpty()) }
    var displayCurrency by rememberSaveable(profile?.id) { mutableStateOf(profile?.displayCurrency ?: state.displayCurrency) }
    var defaultCurrency by rememberSaveable(profile?.id) { mutableStateOf(state.defaultCurrency) }
    var salary by rememberSaveable(profile?.id) { mutableStateOf(profile?.salary?.takeIf { it > 0 }?.toString().orEmpty()) }
    var salaryCurrency by rememberSaveable(profile?.id) { mutableStateOf(profile?.salaryCurrency ?: state.defaultCurrency) }
    var cushion by rememberSaveable(profile?.id) { mutableStateOf(profile?.cushion?.takeIf { it > 0 }?.toString().orEmpty()) }
    var cushionCurrency by rememberSaveable(profile?.id) { mutableStateOf(profile?.cushionCurrency ?: state.defaultCurrency) }
    var oldPassword by rememberSaveable { mutableStateOf("") }
    var newPassword by rememberSaveable { mutableStateOf("") }
    var repeatPassword by rememberSaveable { mutableStateOf("") }
    var showPasswordChange by rememberSaveable { mutableStateOf(false) }
    var showUnlink by rememberSaveable { mutableStateOf(false) }
    var unlinkEmail by rememberSaveable { mutableStateOf("") }
    var unlinkPassword by rememberSaveable { mutableStateOf("") }
    var showLogout by rememberSaveable { mutableStateOf(false) }

    Column(Modifier.fillMaxSize().background(Surface)) {
        AppHeader("Настройки", onBack = { viewModel.navigate(AppScreen.HOME) })
        Column(
            Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(horizontal = 18.dp, vertical = 10.dp),
            verticalArrangement = Arrangement.spacedBy(12.dp),
        ) {
            PageTitle("Ваш аккаунт", "Профиль, валюта и параметры приложения")

            SectionCard {
                Text("Профиль", color = Ink, fontSize = 17.sp, fontWeight = FontWeight.ExtraBold)
                Spacer(Modifier.height(10.dp))
                OutlinedTextField(
                    value = nickname,
                    onValueChange = { nickname = it.take(50) },
                    modifier = Modifier.fillMaxWidth(),
                    label = { Text("Имя") },
                    singleLine = true,
                )
                Spacer(Modifier.height(8.dp))
                Text("${profile?.email ?: state.session?.email.orEmpty()}", color = Muted, fontSize = 13.sp)
                Spacer(Modifier.height(12.dp))
                Text("Валюта отображения", color = Muted, fontSize = 12.sp, fontWeight = FontWeight.Bold)
                CurrencyPicker(displayCurrency, state.currencies, { displayCurrency = it }, Modifier.fillMaxWidth())
                Spacer(Modifier.height(8.dp))
                Text("Валюта новых записей", color = Muted, fontSize = 12.sp, fontWeight = FontWeight.Bold)
                CurrencyPicker(defaultCurrency, state.currencies, { defaultCurrency = it }, Modifier.fillMaxWidth())
                Spacer(Modifier.height(12.dp))
                PrimaryButton(
                    text = if (state.busy) "Сохраняем…" else "Сохранить профиль",
                    modifier = Modifier.fillMaxWidth(),
                    enabled = !state.busy,
                ) {
                    if (nickname.isBlank()) viewModel.notify("Введите имя", true)
                    else viewModel.saveProfile(nickname, displayCurrency, defaultCurrency)
                }
            }

            SectionCard {
                Text("Финансы", color = Ink, fontSize = 17.sp, fontWeight = FontWeight.ExtraBold)
                Text("Эти значения нужны для прогноза накоплений на главной.", color = Muted, fontSize = 12.sp, lineHeight = 18.sp)
                Spacer(Modifier.height(10.dp))
                CurrencyAmountField(
                    label = "Доход в месяц",
                    value = salary,
                    currency = salaryCurrency,
                    currencies = state.currencies,
                    onValueChange = { salary = it },
                    onCurrencyChange = { salaryCurrency = it },
                )
                Spacer(Modifier.height(8.dp))
                CurrencyAmountField(
                    label = "Финансовая подушка",
                    value = cushion,
                    currency = cushionCurrency,
                    currencies = state.currencies,
                    onValueChange = { cushion = it },
                    onCurrencyChange = { cushionCurrency = it },
                )
                Spacer(Modifier.height(12.dp))
                PrimaryButton(
                    text = if (state.busy) "Сохраняем…" else "Сохранить финансы",
                    modifier = Modifier.fillMaxWidth(),
                    enabled = !state.busy,
                ) {
                    val parsedSalary = parseOptionalAmount(salary)
                    val parsedCushion = parseOptionalAmount(cushion)
                    if (parsedSalary == null || parsedCushion == null) {
                        viewModel.notify("Укажите корректные суммы", true)
                    } else {
                        viewModel.saveFinance(parsedSalary, salaryCurrency, parsedCushion, cushionCurrency)
                    }
                }
            }

            SectionCard {
                Text("Telegram", color = Ink, fontSize = 17.sp, fontWeight = FontWeight.ExtraBold)
                Spacer(Modifier.height(4.dp))
                if (profile?.hasTelegram == true) {
                    Text(
                        profile.telegramUsername?.takeIf(String::isNotBlank)?.let { "Подключён аккаунт @$it" }
                            ?: "Telegram подключён",
                        color = Muted,
                        fontSize = 13.sp,
                    )
                    Spacer(Modifier.height(10.dp))
                    OutlinedButton(
                        onClick = { showUnlink = true },
                        enabled = !state.busy,
                        modifier = Modifier.fillMaxWidth(),
                        shape = RoundedCornerShape(14.dp),
                    ) { Text("Отключить Telegram", color = Ink, fontWeight = FontWeight.Bold) }
                } else {
                    Text("Свяжите аккаунт с Telegram для быстрого входа.", color = Muted, fontSize = 13.sp, lineHeight = 18.sp)
                    Spacer(Modifier.height(10.dp))
                    PrimaryButton(
                        text = "Подключить Telegram",
                        modifier = Modifier.fillMaxWidth(),
                        enabled = !state.busy && state.telegramConfig.telegramBotUsername.isNotBlank(),
                        onClick = onTelegramLink,
                    )
                    if (state.telegramConfig.telegramBotUsername.isBlank()) {
                        Text("Telegram-вход не настроен на сервере.", color = Muted, fontSize = 11.sp, modifier = Modifier.padding(top = 6.dp))
                    }
                }
            }

            if (profile?.hasPassword == true) {
                SectionCard {
                    Text("Безопасность", color = Ink, fontSize = 17.sp, fontWeight = FontWeight.ExtraBold)
                    Spacer(Modifier.height(6.dp))
                    OutlinedButton(
                        onClick = { showPasswordChange = true },
                        enabled = !state.busy,
                        modifier = Modifier.fillMaxWidth(),
                        shape = RoundedCornerShape(14.dp),
                    ) { Text("Изменить пароль", color = Ink, fontWeight = FontWeight.Bold) }
                }
            }

            SectionCard {
                Text("Сервер", color = Ink, fontSize = 17.sp, fontWeight = FontWeight.ExtraBold)
                Spacer(Modifier.height(5.dp))
                Text(state.serverOrigin, color = Muted, fontSize = 13.sp)
                Text("При смене адреса потребуется войти в аккаунт заново.", color = Muted, fontSize = 11.sp, lineHeight = 16.sp)
                Spacer(Modifier.height(10.dp))
                OutlinedButton(
                    onClick = { viewModel.navigate(AppScreen.SERVER_SETUP) },
                    modifier = Modifier.fillMaxWidth(),
                    shape = RoundedCornerShape(14.dp),
                ) { Text("Изменить адрес сервера", color = Ink, fontWeight = FontWeight.Bold) }
            }

            SectionCard {
                Row(verticalAlignment = Alignment.CenterVertically) {
                    androidx.compose.material3.Icon(Icons.Rounded.Logout, contentDescription = null, tint = Red)
                    TextButton(onClick = { showLogout = true }, modifier = Modifier.weight(1f)) {
                        Text("Выйти из аккаунта", color = Red, fontWeight = FontWeight.Bold)
                    }
                }
            }
            Spacer(Modifier.height(12.dp))
        }
    }

    if (showPasswordChange) {
        AlertDialog(
            onDismissRequest = { showPasswordChange = false },
            title = { Text("Изменить пароль") },
            text = {
                Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                    PasswordField("Текущий пароль", oldPassword) { oldPassword = it }
                    PasswordField("Новый пароль", newPassword) { newPassword = it }
                    PasswordField("Повторите новый пароль", repeatPassword) { repeatPassword = it }
                    Text("Минимум 8 символов", color = Muted, fontSize = 11.sp)
                }
            },
            confirmButton = {
                TextButton(
                    enabled = !state.busy,
                    onClick = {
                        when {
                            oldPassword.isBlank() -> viewModel.notify("Введите текущий пароль", true)
                            newPassword.length < 8 -> viewModel.notify("Новый пароль должен содержать не менее 8 символов", true)
                            newPassword != repeatPassword -> viewModel.notify("Пароли не совпадают", true)
                            else -> {
                                viewModel.changePassword(oldPassword, newPassword)
                                oldPassword = ""
                                newPassword = ""
                                repeatPassword = ""
                                showPasswordChange = false
                            }
                        }
                    },
                ) { Text("Сохранить", color = Orange, fontWeight = FontWeight.Bold) }
            },
            dismissButton = { TextButton(onClick = { showPasswordChange = false }) { Text("Отмена") } },
        )
    }

    if (showUnlink) {
        val needsCredentials = profile?.hasPassword != true
        AlertDialog(
            onDismissRequest = { showUnlink = false },
            title = { Text(if (needsCredentials) "Отключить Telegram" else "Отключить Telegram?") },
            text = {
                if (needsCredentials) {
                    Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                        Text("Перед отключением добавьте email и пароль, чтобы сохранить доступ к аккаунту.", color = Muted, fontSize = 13.sp, lineHeight = 18.sp)
                        OutlinedTextField(
                            value = unlinkEmail,
                            onValueChange = { unlinkEmail = it.take(160) },
                            modifier = Modifier.fillMaxWidth(),
                            label = { Text("Email") },
                            singleLine = true,
                            keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Email),
                        )
                        OutlinedTextField(
                            value = unlinkPassword,
                            onValueChange = { unlinkPassword = it },
                            modifier = Modifier.fillMaxWidth(),
                            label = { Text("Новый пароль") },
                            singleLine = true,
                            visualTransformation = PasswordVisualTransformation(),
                            keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Password),
                        )
                    }
                } else {
                    Text("Telegram перестанет использоваться для входа. Доступ по email и паролю останется.")
                }
            },
            confirmButton = {
                TextButton(
                    enabled = !state.busy,
                    onClick = {
                        if (needsCredentials) {
                            when {
                                !unlinkEmail.contains('@') -> viewModel.notify("Введите корректный email", true)
                                unlinkPassword.length < 8 -> viewModel.notify("Пароль должен содержать не менее 8 символов", true)
                                else -> {
                                    viewModel.unlinkTelegram(unlinkEmail, unlinkPassword)
                                    unlinkEmail = ""
                                    unlinkPassword = ""
                                    showUnlink = false
                                }
                            }
                        } else {
                            viewModel.unlinkTelegram()
                            showUnlink = false
                        }
                    },
                ) { Text("Отключить", color = Red, fontWeight = FontWeight.Bold) }
            },
            dismissButton = { TextButton(onClick = { showUnlink = false }) { Text("Отмена") } },
        )
    }

    if (showLogout) {
        AlertDialog(
            onDismissRequest = { showLogout = false },
            title = { Text("Выйти из аккаунта?") },
            text = { Text("Вы сможете войти снова с теми же данными.") },
            confirmButton = {
                TextButton(onClick = { showLogout = false; viewModel.logout() }) {
                    Text("Выйти", color = Red, fontWeight = FontWeight.Bold)
                }
            },
            dismissButton = { TextButton(onClick = { showLogout = false }) { Text("Отмена") } },
        )
    }
}

@Composable
private fun CurrencyAmountField(
    label: String,
    value: String,
    currency: String,
    currencies: List<String>,
    onValueChange: (String) -> Unit,
    onCurrencyChange: (String) -> Unit,
) {
    Column {
        Text(label, color = Muted, fontSize = 12.sp, fontWeight = FontWeight.Bold)
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            OutlinedTextField(
                value = value,
                onValueChange = { input -> onValueChange(input.filter { it.isDigit() || it == '.' || it == ',' }.take(14)) },
                modifier = Modifier.weight(1f),
                label = { Text("Сумма") },
                singleLine = true,
                keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Decimal),
            )
            CurrencyPicker(currency, currencies, onCurrencyChange)
        }
    }
}

@Composable
private fun PasswordField(label: String, value: String, onChange: (String) -> Unit) {
    OutlinedTextField(
        value = value,
        onValueChange = onChange,
        modifier = Modifier.fillMaxWidth(),
        label = { Text(label) },
        singleLine = true,
        visualTransformation = PasswordVisualTransformation(),
        keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Password),
    )
}

private fun parseOptionalAmount(value: String): Double? {
    if (value.isBlank()) return 0.0
    return value.trim().replace(" ", "").replace(',', '.').toDoubleOrNull()?.takeIf { it >= 0.0 }
}
