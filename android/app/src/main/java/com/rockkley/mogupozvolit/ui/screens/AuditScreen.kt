package com.rockkley.mogupozvolit.ui.screens

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Add
import androidx.compose.material.icons.rounded.CheckCircle
import androidx.compose.material.icons.rounded.Home
import androidx.compose.material.icons.rounded.KeyboardArrowLeft
import androidx.compose.material.icons.rounded.KeyboardArrowRight
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.Checkbox
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateListOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.rockkley.mogupozvolit.data.model.Item
import com.rockkley.mogupozvolit.data.model.ItemPayload
import com.rockkley.mogupozvolit.ui.AppScreen
import com.rockkley.mogupozvolit.ui.AppUiState
import com.rockkley.mogupozvolit.ui.AppViewModel
import com.rockkley.mogupozvolit.ui.theme.Divider
import com.rockkley.mogupozvolit.ui.theme.Ink
import com.rockkley.mogupozvolit.ui.theme.Muted
import com.rockkley.mogupozvolit.ui.theme.Orange
import com.rockkley.mogupozvolit.ui.theme.Paper
import com.rockkley.mogupozvolit.ui.theme.Purple
import com.rockkley.mogupozvolit.ui.theme.Surface

private data class AuditSuggestion(val id: String, val title: String, val category: String)
private data class AuditStep(val title: String, val emoji: String, val hint: String, val suggestions: List<AuditSuggestion>)

private class AuditDraft(
    selectedValue: Boolean,
    titleValue: String,
    amountValue: String,
    currencyValue: String,
    categoryValue: String,
    customValue: Boolean = false,
) {
    var selected by mutableStateOf(selectedValue)
    var title by mutableStateOf(titleValue)
    var amount by mutableStateOf(amountValue)
    var currency by mutableStateOf(currencyValue)
    var category by mutableStateOf(categoryValue)
    val custom = customValue
}

private val AUDIT_STEPS = listOf(
    AuditStep("Жильё", "🏠", "Проверьте постоянные платежи за жильё.", listOf(
        AuditSuggestion("rent", "Аренда жилья", "rent"),
        AuditSuggestion("mortgage", "Ипотека", "loan"),
        AuditSuggestion("utilities", "Коммунальные платежи (ЖКХ)", "utilities"),
    )),
    AuditStep("Связь и цифровые сервисы", "📡", "Возможно, у вас есть такие платежи.", listOf(
        AuditSuggestion("mobile", "Мобильная связь", "internet"),
        AuditSuggestion("home_inet", "Домашний интернет", "internet"),
        AuditSuggestion("tv", "Телевидение", "subscription"),
        AuditSuggestion("vpn", "VPN", "subscription"),
        AuditSuggestion("cloud", "Облачные сервисы", "subscription"),
    )),
    AuditStep("Подписки", "🎵", "Вспомните цифровые, музыкальные и игровые подписки.", listOf(
        AuditSuggestion("video", "Видео (YouTube, Кинопоиск…)", "subscription"),
        AuditSuggestion("music", "Музыка", "subscription"),
        AuditSuggestion("games", "Игры и игровые сервисы", "subscription"),
        AuditSuggestion("edu", "Обучение и курсы", "education"),
        AuditSuggestion("ai", "AI-сервисы", "subscription"),
    )),
    AuditStep("Финансовые обязательства", "💳", "Не забудьте про кредиты и страховки.", listOf(
        AuditSuggestion("consumer_loan", "Потребительский кредит", "loan"),
        AuditSuggestion("installment", "Рассрочка", "loan"),
        AuditSuggestion("car_loan", "Автокредит", "loan"),
        AuditSuggestion("insurance", "Страховка (ОСАГО, КАСКО…)", "insurance"),
    )),
    AuditStep("Проверка забытых расходов", "🔍", "Добавьте небольшие расходы, которые легко упустить.", listOf(
        AuditSuggestion("banking", "Банковское обслуживание", "other"),
        AuditSuggestion("intercom", "Домофон / охрана", "utilities"),
        AuditSuggestion("coffee", "Кофе навынос", "food"),
        AuditSuggestion("delivery", "Доставка еды", "food"),
        AuditSuggestion("gym_fee", "Спортзал / секции", "gym"),
        AuditSuggestion("other_dig", "Другие сервисы", "subscription"),
    )),
)

@Composable
fun AuditScreen(state: AppUiState, viewModel: AppViewModel) {
    var phase by rememberSaveable { mutableStateOf("start") }
    var stepIndex by rememberSaveable { mutableStateOf(0) }
    val created = remember { mutableStateListOf<ItemPayload>() }
    val drafts = remember(state.expenses, state.defaultCurrency) {
        AUDIT_STEPS.map { step ->
            mutableStateListOf<AuditDraft>().apply {
                step.suggestions.forEach { suggestion ->
                    val existing = state.expenses.firstOrNull {
                        it.expenseKind == "recurring" && it.title.trim().equals(suggestion.title.trim(), ignoreCase = true)
                    }
                    add(
                        AuditDraft(
                            selectedValue = existing != null,
                            titleValue = existing?.title ?: suggestion.title,
                            amountValue = existing?.price?.toString().orEmpty(),
                            currencyValue = existing?.currency ?: state.defaultCurrency,
                            categoryValue = existing?.category ?: suggestion.category,
                        ),
                    )
                }
            }
        }
    }

    val backAction = {
        when {
            phase == "step" && stepIndex > 0 -> stepIndex -= 1
            phase == "results" -> phase = "step"
            else -> viewModel.navigate(AppScreen.HOME)
        }
    }

    Column(Modifier.fillMaxSize().background(Surface)) {
        AppHeader("Финансовый аудит", onBack = backAction)
        when (phase) {
            "start" -> AuditIntro(onStart = { phase = "step" })
            "step" -> {
                val step = AUDIT_STEPS[stepIndex]
                val stepDrafts = drafts[stepIndex]
                val total = stepDrafts.filter { it.selected }.sumOf { draft ->
                    val amount = draft.amount.trim().replace(" ", "").replace(',', '.').toDoubleOrNull() ?: 0.0
                    convertToBase(amount, draft.currency, state.displayCurrency, state.rates)
                }
                Row(Modifier.fillMaxWidth().padding(horizontal = 20.dp, vertical = 4.dp), verticalAlignment = Alignment.CenterVertically) {
                    Text("Шаг ${stepIndex + 1} из ${AUDIT_STEPS.size}", modifier = Modifier.weight(1f), color = Muted, fontSize = 12.sp, fontWeight = FontWeight.Bold)
                    Text("${created.size} расходов", color = Purple, fontSize = 12.sp, fontWeight = FontWeight.Bold)
                }
                LinearProgressIndicator(
                    progress = { (stepIndex + 1f) / AUDIT_STEPS.size },
                    modifier = Modifier.fillMaxWidth().padding(horizontal = 20.dp).height(5.dp).clip(CircleShape),
                    color = Orange,
                    trackColor = Divider,
                )
                Column(Modifier.weight(1f).verticalScroll(rememberScrollState()).padding(bottom = 12.dp)) {
                    PageTitle("${step.emoji} ${step.title}", step.hint)
                    Text("Отметьте подходящие расходы и укажите сумму за месяц.", modifier = Modifier.padding(horizontal = 22.dp), color = Muted, fontSize = 12.sp)
                    Spacer(Modifier.height(10.dp))
                    stepDrafts.forEachIndexed { index, draft ->
                        AuditDraftCard(draft, state, onRemove = if (draft.custom) ({ stepDrafts.removeAt(index) }) else null)
                    }
                    OutlinedButton(
                        onClick = {
                            stepDrafts.add(AuditDraft(true, "", "", state.defaultCurrency, "other", true))
                        },
                        modifier = Modifier.fillMaxWidth().padding(horizontal = 20.dp),
                        shape = RoundedCornerShape(14.dp),
                    ) {
                        Icon(Icons.Rounded.Add, contentDescription = null, tint = Orange)
                        Text("Добавить свой расход", color = Orange, fontWeight = FontWeight.Bold)
                    }
                    Row(Modifier.fillMaxWidth().padding(horizontal = 22.dp, vertical = 12.dp), verticalAlignment = Alignment.CenterVertically) {
                        Text("Сумма выбранных расходов", modifier = Modifier.weight(1f), color = Muted, fontSize = 12.sp)
                        Text("${formatMoney(total, state.displayCurrency)} / мес.", color = Ink, fontWeight = FontWeight.ExtraBold, fontSize = 14.sp)
                    }
                }
                Row(Modifier.fillMaxWidth().padding(horizontal = 20.dp, vertical = 10.dp), horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                    if (stepIndex > 0) {
                        OutlinedButton(onClick = { stepIndex -= 1 }, enabled = !state.busy, modifier = Modifier.weight(1f).height(50.dp), shape = RoundedCornerShape(14.dp)) {
                            Icon(Icons.Rounded.KeyboardArrowLeft, contentDescription = null)
                            Text("Назад")
                        }
                    }
                    Button(
                        onClick = {
                            val payloads = stepDrafts.mapNotNull { draft ->
                                val amount = draft.amount.trim().replace(" ", "").replace(',', '.').toDoubleOrNull() ?: 0.0
                                if (!draft.selected || draft.title.isBlank() || amount <= 0.0) null else {
                                    ItemPayload(
                                        title = draft.title.trim(),
                                        price = amount,
                                        currency = draft.currency,
                                        expenseKind = "recurring",
                                        category = draft.category.ifBlank { "other" },
                                        period = "monthly",
                                        source = "audit",
                                    )
                                }
                            }
                            val onContinue = {
                                if (stepIndex == AUDIT_STEPS.lastIndex) phase = "results" else stepIndex += 1
                            }
                            if (payloads.isEmpty()) onContinue() else viewModel.addAuditItems(payloads) { ok ->
                                if (ok) {
                                    created.removeAll { saved -> payloads.any { it.title.trim().equals(saved.title.trim(), ignoreCase = true) } }
                                    created.addAll(payloads)
                                    onContinue()
                                }
                            }
                        },
                        enabled = !state.busy,
                        modifier = Modifier.weight(1f).height(50.dp),
                        colors = ButtonDefaults.buttonColors(containerColor = Orange),
                        shape = RoundedCornerShape(14.dp),
                    ) {
                        Text(if (state.busy) "Сохраняем…" else if (stepIndex == AUDIT_STEPS.lastIndex) "Завершить" else "Продолжить", fontWeight = FontWeight.Bold)
                        if (stepIndex != AUDIT_STEPS.lastIndex) Icon(Icons.Rounded.KeyboardArrowRight, contentDescription = null)
                    }
                }
                androidx.compose.material3.TextButton(
                    onClick = { if (stepIndex == AUDIT_STEPS.lastIndex) phase = "results" else stepIndex += 1 },
                    enabled = !state.busy,
                    modifier = Modifier.align(Alignment.CenterHorizontally),
                ) { Text("Пропустить шаг", color = Muted) }
            }
            else -> AuditResults(created, state, onFinish = { viewModel.navigate(AppScreen.HOME) })
        }
    }
}

@Composable
private fun AuditIntro(onStart: () -> Unit) {
    Column(Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(horizontal = 22.dp, vertical = 16.dp), verticalArrangement = Arrangement.spacedBy(14.dp)) {
        Text("Проверь расходы, которые легко забыть", color = Ink, fontSize = 23.sp, fontWeight = FontWeight.ExtraBold, lineHeight = 30.sp)
        Text("Пройдём по основным категориям. Отметь подходящие пункты, укажи месячную сумму — и записи попадут в раздел трат.", color = Muted, fontSize = 14.sp, lineHeight = 22.sp)
        AUDIT_STEPS.forEachIndexed { index, step ->
            Card(colors = CardDefaults.cardColors(containerColor = Paper), shape = RoundedCornerShape(16.dp), border = androidx.compose.foundation.BorderStroke(1.dp, Divider)) {
                Row(Modifier.fillMaxWidth().padding(14.dp), verticalAlignment = Alignment.CenterVertically) {
                    Text(step.emoji, fontSize = 24.sp)
                    Column(Modifier.weight(1f).padding(start = 12.dp)) {
                        Text("${index + 1}. ${step.title}", color = Ink, fontWeight = FontWeight.Bold, fontSize = 14.sp)
                        Text("${step.suggestions.size} подсказок", color = Muted, fontSize = 11.sp)
                    }
                }
            }
        }
        Spacer(Modifier.height(6.dp))
        Button(onClick = onStart, modifier = Modifier.fillMaxWidth().height(52.dp), colors = ButtonDefaults.buttonColors(containerColor = Orange), shape = RoundedCornerShape(15.dp)) {
            Text("Начать аудит", fontWeight = FontWeight.Bold)
        }
    }
}

@Composable
private fun AuditDraftCard(draft: AuditDraft, state: AppUiState, onRemove: (() -> Unit)?) {
    Card(
        Modifier.fillMaxWidth().padding(horizontal = 18.dp, vertical = 4.dp),
        colors = CardDefaults.cardColors(containerColor = if (draft.selected) Color(0xFFFFF7F2) else Paper),
        shape = RoundedCornerShape(16.dp),
        border = androidx.compose.foundation.BorderStroke(1.dp, if (draft.selected) Orange.copy(alpha = .45f) else Divider.copy(alpha = .65f)),
    ) {
        Column(Modifier.padding(12.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Checkbox(checked = draft.selected, onCheckedChange = { draft.selected = it }, colors = androidx.compose.material3.CheckboxDefaults.colors(checkedColor = Orange))
                if (draft.custom) {
                    OutlinedTextField(draft.title, { draft.title = it.take(100) }, modifier = Modifier.weight(1f), label = { Text("Название расхода") }, singleLine = true)
                } else {
                    Column(Modifier.weight(1f).padding(start = 4.dp)) {
                        Text(draft.title, color = Ink, fontSize = 13.sp, fontWeight = FontWeight.Bold, maxLines = 2, overflow = TextOverflow.Ellipsis)
                        Text("${categoryEmoji(draft.category)} ${categoryName(draft.category)}", color = Muted, fontSize = 10.sp)
                    }
                }
                if (onRemove != null) IconButton(onClick = onRemove, modifier = Modifier.size(32.dp)) {
                    Text("×", color = Muted, fontSize = 22.sp)
                }
            }
            Row(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalAlignment = Alignment.Top) {
                OutlinedTextField(
                    value = draft.amount,
                    onValueChange = { draft.amount = it.filter { ch -> ch.isDigit() || ch == '.' || ch == ',' }.take(14) },
                    modifier = Modifier.weight(1f),
                    label = { Text("Сумма в месяц") },
                    keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Decimal),
                    singleLine = true,
                )
                Column {
                    Text("Валюта", fontSize = 11.sp, color = Muted, fontWeight = FontWeight.Bold)
                    CurrencyPicker(draft.currency, state.currencies, { draft.currency = it })
                }
            }
            if (draft.custom) {
                ChoiceDropdown("Категория", draft.category, categoryOptions, { draft.category = it }, Modifier.fillMaxWidth())
            }
        }
    }
}

@Composable
private fun AuditResults(created: List<ItemPayload>, state: AppUiState, onFinish: () -> Unit) {
    val groups = created.groupBy { it.category.orEmpty() }.mapValues { (_, items) ->
        items.sumOf { convertToBase(it.price, it.currency, state.displayCurrency, state.rates) }
    }.entries.sortedByDescending { it.value }
    val monthlyTotal = groups.sumOf { it.value }
    Column(Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(horizontal = 22.dp, vertical = 20.dp), verticalArrangement = Arrangement.spacedBy(14.dp)) {
        Box(Modifier.size(64.dp).clip(CircleShape).background(Color(0xFFE8F7EC)), contentAlignment = Alignment.Center) {
            Icon(Icons.Rounded.CheckCircle, contentDescription = null, tint = Color(0xFF16A34A), modifier = Modifier.size(38.dp))
        }
        Text("Аудит завершён", color = Ink, fontSize = 24.sp, fontWeight = FontWeight.ExtraBold)
        Text("Добавлено расходов: ${created.size}", color = Muted, fontSize = 14.sp)
        Card(colors = CardDefaults.cardColors(containerColor = Color(0xFFFFF2E9)), shape = RoundedCornerShape(18.dp)) {
            Column(Modifier.fillMaxWidth().padding(16.dp)) {
                Text("Найденные регулярные расходы", color = Muted, fontSize = 12.sp, fontWeight = FontWeight.Bold)
                Spacer(Modifier.height(5.dp))
                Text("${formatMoney(monthlyTotal, state.displayCurrency)} / месяц", color = Orange, fontSize = 22.sp, fontWeight = FontWeight.Black)
            }
        }
        groups.forEach { (category, total) ->
            Row(Modifier.fillMaxWidth().padding(vertical = 3.dp), verticalAlignment = Alignment.CenterVertically) {
                Text("${categoryEmoji(category)} ${categoryName(category)}", modifier = Modifier.weight(1f), color = Ink, fontSize = 13.sp, fontWeight = FontWeight.Bold)
                Text(formatMoney(total, state.displayCurrency), color = Ink, fontSize = 13.sp, fontWeight = FontWeight.ExtraBold)
            }
        }
        Spacer(Modifier.height(6.dp))
        Button(onClick = onFinish, modifier = Modifier.fillMaxWidth().height(52.dp), colors = ButtonDefaults.buttonColors(containerColor = Orange), shape = RoundedCornerShape(15.dp)) {
            Icon(Icons.Rounded.Home, contentDescription = null)
            Text("На главную", modifier = Modifier.padding(start = 8.dp), fontWeight = FontWeight.Bold)
        }
    }
}
