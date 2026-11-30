package com.rockkley.mogupozvolit.ui.screens

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.ArrowBack
import androidx.compose.material.icons.rounded.Close
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Surface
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
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.compose.ui.window.Dialog
import com.rockkley.mogupozvolit.data.model.Item
import com.rockkley.mogupozvolit.data.model.ItemPayload
import com.rockkley.mogupozvolit.ui.AppUiState
import com.rockkley.mogupozvolit.ui.theme.Divider
import com.rockkley.mogupozvolit.ui.theme.Ink
import com.rockkley.mogupozvolit.ui.theme.Muted
import com.rockkley.mogupozvolit.ui.theme.Orange
import com.rockkley.mogupozvolit.ui.theme.Paper
import com.rockkley.mogupozvolit.ui.theme.Red
import com.rockkley.mogupozvolit.ui.theme.Surface as White

@Composable
fun AppHeader(
    title: String,
    onBack: (() -> Unit)? = null,
    action: (@Composable () -> Unit)? = null,
) {
    Row(
        modifier = Modifier.fillMaxWidth().heightIn(min = 64.dp).background(White)
            .padding(horizontal = 18.dp, vertical = 10.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Box(Modifier.width(42.dp), contentAlignment = Alignment.CenterStart) {
            if (onBack != null) {
                IconButton(onClick = onBack) {
                    Icon(Icons.Rounded.ArrowBack, contentDescription = "Назад", tint = Ink)
                }
            }
        }
        Text(title, modifier = Modifier.weight(1f), fontSize = 18.sp, fontWeight = FontWeight.ExtraBold, color = Ink, maxLines = 1)
        Box(Modifier.widthIn(min = 42.dp), contentAlignment = Alignment.CenterEnd) { action?.invoke() }
    }
}

@Composable
fun PageTitle(title: String, subtitle: String? = null) {
    Column(Modifier.fillMaxWidth().padding(horizontal = 22.dp, vertical = 10.dp)) {
        Text(title, fontSize = 24.sp, fontWeight = FontWeight.ExtraBold, color = Ink)
        if (!subtitle.isNullOrBlank()) {
            Spacer(Modifier.height(4.dp))
            Text(subtitle, fontSize = 14.sp, lineHeight = 20.sp, color = Muted)
        }
    }
}

@Composable
fun SectionCard(
    modifier: Modifier = Modifier,
    containerColor: Color = White,
    content: @Composable ColumnScope.() -> Unit,
) {
    Card(
        modifier = modifier.fillMaxWidth(),
        shape = RoundedCornerShape(20.dp),
        colors = CardDefaults.cardColors(containerColor = containerColor),
        border = BorderStroke(1.dp, Divider.copy(alpha = .65f)),
        elevation = CardDefaults.cardElevation(defaultElevation = 1.dp),
    ) {
        Column(Modifier.padding(16.dp), content = content)
    }
}

@Composable
fun PrimaryButton(
    text: String,
    modifier: Modifier = Modifier,
    enabled: Boolean = true,
    onClick: () -> Unit,
) {
    Button(
        onClick = onClick,
        modifier = modifier.heightIn(min = 50.dp),
        enabled = enabled,
        colors = ButtonDefaults.buttonColors(containerColor = Orange, disabledContainerColor = Orange.copy(alpha = .45f)),
        shape = RoundedCornerShape(15.dp),
    ) {
        Text(text, fontWeight = FontWeight.Bold)
    }
}

@Composable
fun PillButton(
    text: String,
    selected: Boolean,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
) {
    OutlinedButton(
        onClick = onClick,
        modifier = modifier.heightIn(min = 40.dp),
        border = BorderStroke(1.dp, if (selected) Orange else Divider),
        colors = ButtonDefaults.outlinedButtonColors(
            containerColor = if (selected) Orange.copy(alpha = .10f) else Color.Transparent,
            contentColor = if (selected) Orange else Muted,
        ),
        shape = RoundedCornerShape(50),
    ) {
        Text(text, fontSize = 13.sp, fontWeight = if (selected) FontWeight.Bold else FontWeight.Medium, maxLines = 1)
    }
}

@Composable
fun CurrencyPicker(
    currency: String,
    currencies: List<String>,
    onSelect: (String) -> Unit,
    modifier: Modifier = Modifier,
) {
    var expanded by remember { mutableStateOf(false) }
    Box(modifier) {
        OutlinedButton(onClick = { expanded = true }, shape = RoundedCornerShape(12.dp)) {
            Text(currency, color = Ink, fontWeight = FontWeight.Bold)
        }
        DropdownMenu(expanded = expanded, onDismissRequest = { expanded = false }) {
            (currencies.ifEmpty { listOf("USD", "EUR", "RUB") }).forEach { code ->
                DropdownMenuItem(
                    text = { Text(code) },
                    onClick = { expanded = false; onSelect(code) },
                )
            }
        }
    }
}

@Composable
fun ChoiceDropdown(
    label: String,
    selected: String,
    options: List<Pair<String, String>>,
    onSelect: (String) -> Unit,
    modifier: Modifier = Modifier,
) {
    var expanded by remember { mutableStateOf(false) }
    Column(modifier) {
        Text(label, fontSize = 12.sp, color = Muted, fontWeight = FontWeight.Bold)
        Spacer(Modifier.height(5.dp))
        Box {
            OutlinedButton(onClick = { expanded = true }, modifier = Modifier.fillMaxWidth(), shape = RoundedCornerShape(12.dp)) {
                Text(options.firstOrNull { it.first == selected }?.second ?: selected.ifBlank { "Выберите" }, color = Ink)
            }
            DropdownMenu(expanded = expanded, onDismissRequest = { expanded = false }) {
                options.forEach { (value, title) ->
                    DropdownMenuItem(
                        text = { Text(title) },
                        onClick = { expanded = false; onSelect(value) },
                    )
                }
            }
        }
    }
}

@Composable
fun ItemEditorDialog(
    state: AppUiState,
    collection: String,
    item: Item?,
    onDismiss: () -> Unit,
    onSave: (String, Item?, ItemPayload) -> Unit,
) {
    val isExpense = collection == "expenses"
    var title by rememberSaveable(item?.id) { mutableStateOf(item?.title.orEmpty()) }
    var priceText by rememberSaveable(item?.id) { mutableStateOf(item?.price?.toString().orEmpty()) }
    var currency by rememberSaveable(item?.id) { mutableStateOf(item?.currency ?: state.defaultCurrency) }
    var expenseKind by rememberSaveable(item?.id) { mutableStateOf(item?.expenseKind?.ifBlank { "one_time" } ?: "one_time") }
    var category by rememberSaveable(item?.id) { mutableStateOf(item?.category.orEmpty()) }
    var period by rememberSaveable(item?.id) { mutableStateOf(item?.period?.ifBlank { "monthly" } ?: "monthly") }
    var daysText by rememberSaveable(item?.id) { mutableStateOf(item?.periodDays?.takeIf { it > 0 }?.toString().orEmpty()) }
    val parsedPrice = priceText.trim().replace(" ", "").replace(',', '.').toDoubleOrNull()
    val valid = title.trim().isNotEmpty() && (parsedPrice ?: 0.0) > 0 &&
        (!isExpense || expenseKind != "recurring" || period != "every_n_days" || (daysText.toIntOrNull() ?: 0) > 0)

    Dialog(onDismissRequest = onDismiss) {
        Surface(
            modifier = Modifier.fillMaxWidth().heightIn(max = 720.dp),
            shape = RoundedCornerShape(24.dp),
            color = White,
            tonalElevation = 5.dp,
        ) {
            Column {
                Row(Modifier.fillMaxWidth().padding(start = 20.dp, top = 14.dp, end = 8.dp, bottom = 6.dp), verticalAlignment = Alignment.CenterVertically) {
                    Text(if (item == null) if (isExpense) "Новая трата" else "Новая цель" else "Изменить запись", modifier = Modifier.weight(1f), fontWeight = FontWeight.ExtraBold, fontSize = 19.sp)
                    IconButton(onClick = onDismiss) { Icon(Icons.Rounded.Close, contentDescription = "Закрыть") }
                }
                Column(
                    Modifier.weight(1f, fill = false).verticalScroll(rememberScrollState()).padding(horizontal = 20.dp),
                    verticalArrangement = Arrangement.spacedBy(12.dp),
                ) {
                    OutlinedTextField(
                        value = title,
                        onValueChange = { title = it.take(120) },
                        modifier = Modifier.fillMaxWidth(),
                        label = { Text("Название") },
                        singleLine = true,
                    )
                    Row(horizontalArrangement = Arrangement.spacedBy(10.dp), verticalAlignment = Alignment.Top) {
                        OutlinedTextField(
                            value = priceText,
                            onValueChange = { priceText = it.filter { c -> c.isDigit() || c == '.' || c == ',' }.take(14) },
                            modifier = Modifier.weight(1f),
                            label = { Text("Цена") },
                            keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Decimal),
                            singleLine = true,
                        )
                        Column {
                            Text("Валюта", fontSize = 12.sp, color = Muted, fontWeight = FontWeight.Bold)
                            CurrencyPicker(currency, state.currencies, { currency = it })
                        }
                    }
                    if (isExpense) {
                        Text("Тип траты", color = Muted, fontSize = 12.sp, fontWeight = FontWeight.Bold)
                        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                            PillButton("Разовая", expenseKind == "one_time", { expenseKind = "one_time" }, Modifier.weight(1f))
                            PillButton("Регулярная", expenseKind == "recurring", { expenseKind = "recurring" }, Modifier.weight(1f))
                        }
                        ChoiceDropdown("Категория", category, categoryOptions, { category = it }, Modifier.fillMaxWidth())
                        if (expenseKind == "recurring") {
                            ChoiceDropdown("Периодичность", period, periodOptions, { period = it }, Modifier.fillMaxWidth())
                            if (period == "every_n_days") {
                                OutlinedTextField(
                                    value = daysText,
                                    onValueChange = { daysText = it.filter(Char::isDigit).take(3) },
                                    modifier = Modifier.fillMaxWidth(),
                                    label = { Text("Каждые сколько дней") },
                                    keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Number),
                                    singleLine = true,
                                )
                            }
                        }
                    }
                    Spacer(Modifier.height(2.dp))
                }
                Row(Modifier.fillMaxWidth().padding(16.dp), horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                    OutlinedButton(onClick = onDismiss, modifier = Modifier.weight(1f), shape = RoundedCornerShape(14.dp)) { Text("Отмена") }
                    Button(
                        onClick = {
                            val price = parsedPrice ?: return@Button
                            val payload = if (isExpense) {
                                ItemPayload(
                                    title = title.trim(),
                                    price = price,
                                    currency = currency,
                                    expenseKind = expenseKind,
                                    category = category.takeIf(String::isNotBlank),
                                    period = if (expenseKind == "recurring") period else null,
                                    periodDays = if (expenseKind == "recurring" && period == "every_n_days") daysText.toIntOrNull() else null,
                                    source = item?.source?.takeIf(String::isNotBlank) ?: "manual",
                                )
                            } else {
                                ItemPayload(title = title.trim(), price = price, currency = currency)
                            }
                            onSave(collection, item, payload)
                        },
                        modifier = Modifier.weight(1f),
                        enabled = valid && !state.busy,
                        colors = ButtonDefaults.buttonColors(containerColor = Orange),
                        shape = RoundedCornerShape(14.dp),
                    ) { Text(if (state.busy) "Сохраняем…" else "Сохранить", fontWeight = FontWeight.Bold) }
                }
            }
        }
    }
}

@Composable
fun DeleteConfirmationDialog(item: Item, onCancel: () -> Unit, onConfirm: () -> Unit) {
    AlertDialog(
        onDismissRequest = onCancel,
        title = { Text("Удалить запись?") },
        text = { Text("Удалить «${item.title}»?") },
        confirmButton = { TextButton(onClick = onConfirm) { Text("Удалить", color = Red, fontWeight = FontWeight.Bold) } },
        dismissButton = { TextButton(onClick = onCancel) { Text("Отмена", color = Ink) } },
        containerColor = White,
    )
}

fun formatMoney(amount: Double, currency: String): String {
    val digits = if (amount % 1.0 == 0.0) 0 else 2
    val formatted = String.format(java.util.Locale.US, "%,.${digits}f", amount)
        .replace(',', ' ')
        .replace('.', ',')
    return "$formatted $currency"
}

fun categoryName(category: String): String = when (category) {
    "food" -> "Еда"
    "transport" -> "Транспорт"
    "clothing" -> "Одежда"
    "entertainment" -> "Развлечения"
    "health" -> "Здоровье"
    "gifts" -> "Подарки"
    "loan" -> "Кредиты"
    "subscription" -> "Подписки"
    "utilities" -> "Коммунальные услуги"
    "internet" -> "Связь и интернет"
    "rent" -> "Жильё"
    "insurance" -> "Страхование"
    "gym" -> "Спорт"
    "education" -> "Обучение"
    "animals" -> "Животные"
    "other" -> "Другое"
    else -> "Без категории"
}

fun categoryEmoji(category: String): String = when (category) {
    "food" -> "🍽️"
    "transport" -> "🚕"
    "clothing" -> "👕"
    "entertainment" -> "🎬"
    "health" -> "🩺"
    "gifts" -> "🎁"
    "loan" -> "💳"
    "subscription" -> "📺"
    "utilities" -> "💡"
    "internet" -> "📶"
    "rent" -> "🏠"
    "insurance" -> "🛡️"
    "gym" -> "🏋️"
    "education" -> "📚"
    "animals" -> "🐾"
    "other" -> "🧾"
    else -> "•"
}

fun periodName(period: String, days: Int): String = when (period) {
    "weekly" -> "каждую неделю"
    "monthly" -> "каждый месяц"
    "every_n_days" -> "каждые $days дн."
    else -> ""
}

fun pluralize(value: Int, one: String, few: String, many: String): String {
    return pluralize(value.toLong(), one, few, many)
}

fun pluralize(value: Long, one: String, few: String, many: String): String {
    val n = value % 100L
    return when {
        n in 11L..14L -> many
        value % 10L == 1L -> one
        value % 10L in 2L..4L -> few
        else -> many
    }
}

val categoryOptions = listOf(
    "" to "Без категории",
    "food" to "🍽️ Еда",
    "transport" to "🚕 Транспорт",
    "clothing" to "👕 Одежда",
    "entertainment" to "🎬 Развлечения",
    "health" to "🩺 Здоровье",
    "gifts" to "🎁 Подарки",
    "loan" to "💳 Кредиты",
    "subscription" to "📺 Подписки",
    "utilities" to "💡 Коммунальные услуги",
    "internet" to "📶 Связь и интернет",
    "rent" to "🏠 Жильё",
    "insurance" to "🛡️ Страхование",
    "gym" to "🏋️ Спорт",
    "education" to "📚 Обучение",
    "animals" to "🐾 Животные",
    "other" to "🧾 Другое",
)

val periodOptions = listOf(
    "weekly" to "Каждую неделю",
    "monthly" to "Каждый месяц",
    "every_n_days" to "Через заданное число дней",
)

fun convertToBase(amount: Double, from: String, base: String, rates: Map<String, Double>): Double {
    if (from == base || amount == 0.0) return amount
    val rate = rates[from] ?: return amount
    if (rate <= 0.0) return amount
    return amount / rate
}
