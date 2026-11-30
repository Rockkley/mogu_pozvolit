package com.rockkley.mogupozvolit.ui.screens

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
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
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.ArrowBackIosNew
import androidx.compose.material.icons.rounded.ArrowForwardIos
import androidx.compose.material.icons.rounded.CheckCircle
import androidx.compose.material.icons.rounded.Close
import androidx.compose.material.icons.rounded.FilterList
import androidx.compose.material.icons.rounded.SwapVert
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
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
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.rockkley.mogupozvolit.data.model.Equivalent
import com.rockkley.mogupozvolit.data.model.WishEquivalent
import com.rockkley.mogupozvolit.ui.AppScreen
import com.rockkley.mogupozvolit.ui.AppUiState
import com.rockkley.mogupozvolit.ui.AppViewModel
import com.rockkley.mogupozvolit.ui.theme.Divider
import com.rockkley.mogupozvolit.ui.theme.Green
import com.rockkley.mogupozvolit.ui.theme.Ink
import com.rockkley.mogupozvolit.ui.theme.Muted
import com.rockkley.mogupozvolit.ui.theme.Orange
import com.rockkley.mogupozvolit.ui.theme.Paper
import com.rockkley.mogupozvolit.ui.theme.Surface

@Composable
fun CalculatorScreen(state: AppUiState, viewModel: AppViewModel) {
    var tab by rememberSaveable { mutableStateOf("all") }
    var selectedWishTitle by rememberSaveable { mutableStateOf("") }
    var categoryFilter by rememberSaveable { mutableStateOf("") }
    var descending by rememberSaveable { mutableStateOf(true) }
    val excluded = remember { mutableStateListOf<String>() }
    var selectedTitle by rememberSaveable { mutableStateOf("") }

    LaunchedEffect(tab) {
        categoryFilter = ""
        excluded.clear()
        selectedTitle = ""
        viewModel.loadCalculator(tab)
    }

    val result = state.calculateResult
    val wishes = result?.wishes.orEmpty()
    LaunchedEffect(wishes) {
        if (wishes.none { it.wishTitle == selectedWishTitle }) selectedWishTitle = wishes.firstOrNull()?.wishTitle.orEmpty()
    }
    val currentWish = wishes.firstOrNull { it.wishTitle == selectedWishTitle } ?: wishes.firstOrNull()
    val allEquivalents = currentWish?.equivalents.orEmpty().filter { it.count > 0 }
    val categories = allEquivalents.map { it.category }.filter(String::isNotBlank).distinct().sorted()
    val visible = allEquivalents.filter { categoryFilter.isBlank() || it.category == categoryFilter }
        .filterNot { it.expenseTitle in excluded }
        .sortedWith(if (descending) compareByDescending<Equivalent> { it.count } else compareBy { it.count })
    val best = visible.firstOrNull { it.isBest } ?: visible.maxByOrNull { it.count }
    val titleChoices = wishes.map { it.wishTitle to it.wishTitle }
    val categoryChoices = listOf("" to "Все категории") + categories.map { it to "${categoryEmoji(it)} ${categoryName(it)}" }

    Column(Modifier.fillMaxSize().background(Surface)) {
        AppHeader("Калькулятор", onBack = { viewModel.navigate(AppScreen.HOME) })
        if (state.loading) LinearProgressIndicator(Modifier.fillMaxWidth(), color = Orange)
        Column(Modifier.weight(1f).verticalScroll(rememberScrollState()).padding(bottom = 20.dp)) {
            PageTitle("Во сколько обходится желание?", "Сравни его с привычными расходами и посмотри на разницу.")
            Row(Modifier.fillMaxWidth().padding(horizontal = 20.dp), horizontalArrangement = Arrangement.spacedBy(7.dp)) {
                listOf("all" to "Все", "one_time" to "Разовые", "recurring" to "Регулярные").forEach { (value, label) ->
                    PillButton(label, tab == value, { tab = value }, Modifier.weight(1f))
                }
            }
            Spacer(Modifier.height(14.dp))
            if (wishes.isNotEmpty()) {
                Row(Modifier.fillMaxWidth().padding(horizontal = 20.dp), verticalAlignment = Alignment.CenterVertically) {
                    IconButton(onClick = {
                        val index = wishes.indexOf(currentWish).coerceAtLeast(0)
                        selectedWishTitle = wishes[(index - 1).mod(wishes.size)].wishTitle
                    }) { Icon(Icons.Rounded.ArrowBackIosNew, contentDescription = "Предыдущее желание", tint = Muted) }
                    ChoiceDropdown("Желание", selectedWishTitle, titleChoices, { selectedWishTitle = it; categoryFilter = ""; excluded.clear() }, Modifier.weight(1f))
                    IconButton(onClick = {
                        val index = wishes.indexOf(currentWish).coerceAtLeast(0)
                        selectedWishTitle = wishes[(index + 1).mod(wishes.size)].wishTitle
                    }) { Icon(Icons.Rounded.ArrowForwardIos, contentDescription = "Следующее желание", tint = Muted) }
                }
                currentWish?.let { wish ->
                    Card(
                        Modifier.fillMaxWidth().padding(horizontal = 20.dp, vertical = 4.dp),
                        shape = RoundedCornerShape(18.dp),
                        colors = CardDefaults.cardColors(containerColor = Paper),
                        border = androidx.compose.foundation.BorderStroke(1.dp, Divider.copy(alpha = .7f)),
                    ) {
                        Row(Modifier.padding(15.dp), verticalAlignment = Alignment.CenterVertically) {
                            Column(Modifier.weight(1f)) {
                                Text("ЦЕЛЬ", fontSize = 10.sp, color = Muted, fontWeight = FontWeight.Black, letterSpacing = 1.sp)
                                Text(wish.wishTitle, fontSize = 17.sp, color = Ink, fontWeight = FontWeight.ExtraBold, maxLines = 2, overflow = TextOverflow.Ellipsis)
                            }
                            Text(formatMoney(wish.wishPriceBase, result?.baseCurrency ?: state.displayCurrency), fontWeight = FontWeight.Black, fontSize = 15.sp, color = Orange)
                        }
                    }
                }
                if (best != null) BestEquivalentCard(best, result?.baseCurrency ?: state.displayCurrency)
                Row(
                    Modifier.fillMaxWidth().padding(horizontal = 20.dp, vertical = 12.dp),
                    verticalAlignment = Alignment.Bottom,
                    horizontalArrangement = Arrangement.spacedBy(8.dp),
                ) {
                    if (categories.isNotEmpty()) {
                        ChoiceDropdown("Категория", categoryFilter, categoryChoices, { categoryFilter = it }, Modifier.weight(1f))
                    } else Spacer(Modifier.weight(1f))
                    IconButton(onClick = { descending = !descending }) {
                        Icon(Icons.Rounded.SwapVert, contentDescription = "Сортировать количество", tint = Orange)
                    }
                }
                Row(Modifier.fillMaxWidth().padding(horizontal = 22.dp, vertical = 4.dp), verticalAlignment = Alignment.CenterVertically) {
                    Text("Сравнение трат", modifier = Modifier.weight(1f), color = Ink, fontSize = 17.sp, fontWeight = FontWeight.ExtraBold)
                    Text("${visible.size} вариантов", color = Muted, fontSize = 12.sp)
                }
                if (visible.isEmpty()) {
                    Text("Для этого желания пока нет подходящих трат.", modifier = Modifier.padding(horizontal = 22.dp, vertical = 22.dp), color = Muted, fontSize = 14.sp)
                } else {
                    Column(Modifier.padding(horizontal = 18.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                        visible.forEach { equivalent ->
                            EquivalentRow(
                                equivalent = equivalent,
                                baseCurrency = result?.baseCurrency ?: state.displayCurrency,
                                selected = selectedTitle == equivalent.expenseTitle,
                                onSelect = { selectedTitle = if (selectedTitle == equivalent.expenseTitle) "" else equivalent.expenseTitle },
                                excluded = false,
                                onToggleExcluded = {
                                    if (equivalent.expenseTitle in excluded) excluded.remove(equivalent.expenseTitle) else excluded.add(equivalent.expenseTitle)
                                },
                            )
                        }
                        if (excluded.isNotEmpty()) {
                            Text("Скрыто: ${excluded.size}", modifier = Modifier.clip(CircleShape).clickable { excluded.clear() }.padding(8.dp), color = Muted, fontSize = 12.sp)
                        }
                    }
                }
                result?.summary?.let { summary ->
                    SectionCard(Modifier.padding(horizontal = 18.dp, vertical = 12.dp)) {
                        Text("Итого по расходам", fontSize = 16.sp, fontWeight = FontWeight.ExtraBold)
                        Spacer(Modifier.height(8.dp))
                        FinanceMetric("В месяц", formatMoney(summary.totalMonthly, summary.baseCurrency))
                        FinanceMetric("В неделю", formatMoney(summary.totalWeekly, summary.baseCurrency))
                    }
                }
            } else if (state.loading) {
                Box(Modifier.fillMaxWidth().height(180.dp), contentAlignment = Alignment.Center) { CircularProgressIndicator(color = Orange) }
            } else {
                Column(Modifier.padding(26.dp)) {
                    Text("Добавь цель и траты", fontSize = 21.sp, color = Ink, fontWeight = FontWeight.ExtraBold)
                    Spacer(Modifier.height(6.dp))
                    Text("Когда появятся обе записи, калькулятор сравнит их автоматически.", color = Muted, fontSize = 14.sp, lineHeight = 21.sp)
                }
            }
        }
    }
}

@Composable
private fun BestEquivalentCard(equivalent: Equivalent, baseCurrency: String) {
    Card(
        Modifier.fillMaxWidth().padding(horizontal = 20.dp, vertical = 7.dp),
        shape = RoundedCornerShape(18.dp),
        colors = CardDefaults.cardColors(containerColor = Color(0xFFFFF2E9)),
        border = androidx.compose.foundation.BorderStroke(1.dp, Orange.copy(alpha = .25f)),
    ) {
        Row(Modifier.padding(15.dp), verticalAlignment = Alignment.CenterVertically) {
            Icon(Icons.Rounded.CheckCircle, contentDescription = null, tint = Green)
            Column(Modifier.weight(1f).padding(horizontal = 10.dp)) {
                Text("Выгодный эквивалент", color = Muted, fontSize = 11.sp, fontWeight = FontWeight.Bold)
                Text(equivalent.expenseTitle, color = Ink, fontSize = 15.sp, fontWeight = FontWeight.ExtraBold, maxLines = 1, overflow = TextOverflow.Ellipsis)
            }
            Column(horizontalAlignment = Alignment.End) {
                Text("×${equivalent.count}", color = Orange, fontSize = 19.sp, fontWeight = FontWeight.Black)
                Text(formatMoney(equivalent.expensePriceBase, baseCurrency), color = Muted, fontSize = 10.sp)
            }
        }
    }
}

@Composable
private fun EquivalentRow(
    equivalent: Equivalent,
    baseCurrency: String,
    selected: Boolean,
    onSelect: () -> Unit,
    excluded: Boolean,
    onToggleExcluded: () -> Unit,
) {
    Card(
        Modifier.fillMaxWidth().clickable(onClick = onSelect),
        shape = RoundedCornerShape(17.dp),
        colors = CardDefaults.cardColors(containerColor = if (selected) Color(0xFFFFF7F2) else Paper),
        border = androidx.compose.foundation.BorderStroke(1.dp, if (selected) Orange.copy(alpha = .6f) else Divider.copy(alpha = .6f)),
    ) {
        Row(Modifier.fillMaxWidth().padding(start = 13.dp, end = 7.dp, top = 12.dp, bottom = 12.dp), verticalAlignment = Alignment.CenterVertically) {
            Box(Modifier.size(36.dp).clip(CircleShape).background(Color.White), contentAlignment = Alignment.Center) {
                Text(categoryEmoji(equivalent.category), fontSize = 17.sp)
            }
            Column(Modifier.weight(1f).padding(horizontal = 10.dp)) {
                Text(equivalent.expenseTitle, color = Ink, fontSize = 13.sp, fontWeight = FontWeight.ExtraBold, maxLines = 1, overflow = TextOverflow.Ellipsis)
                Text("${categoryName(equivalent.category)} · ${formatMoney(equivalent.expensePrice, equivalent.expenseCurrency)}", color = Muted, fontSize = 11.sp, maxLines = 1, overflow = TextOverflow.Ellipsis)
            }
            Column(horizontalAlignment = Alignment.End) {
                Text("×${equivalent.count}", color = if (equivalent.isBest) Orange else Ink, fontSize = 17.sp, fontWeight = FontWeight.Black)
                Text(formatMoney(equivalent.expensePriceBase, baseCurrency), color = Muted, fontSize = 10.sp)
            }
            IconButton(onClick = onToggleExcluded, modifier = Modifier.size(34.dp)) {
                Icon(if (excluded) Icons.Rounded.Close else Icons.Rounded.FilterList, contentDescription = "Исключить из сравнения", tint = Muted)
            }
        }
    }
}
