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
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.AccountBalanceWallet
import androidx.compose.material.icons.rounded.AddCard
import androidx.compose.material.icons.rounded.Calculate
import androidx.compose.material.icons.rounded.EmojiEvents
import androidx.compose.material.icons.rounded.ExpandMore
import androidx.compose.material.icons.rounded.Favorite
import androidx.compose.material.icons.rounded.Lightbulb
import androidx.compose.material.icons.rounded.Settings
import androidx.compose.material.icons.rounded.Shuffle
import androidx.compose.material.icons.rounded.Star
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Brush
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
import com.rockkley.mogupozvolit.ui.theme.Blue
import com.rockkley.mogupozvolit.ui.theme.Divider
import com.rockkley.mogupozvolit.ui.theme.Green
import com.rockkley.mogupozvolit.ui.theme.Ink
import com.rockkley.mogupozvolit.ui.theme.Muted
import com.rockkley.mogupozvolit.ui.theme.Orange
import com.rockkley.mogupozvolit.ui.theme.Paper
import com.rockkley.mogupozvolit.ui.theme.Purple
import com.rockkley.mogupozvolit.ui.theme.Surface
import kotlin.math.ceil

@Composable
fun HomeScreen(state: AppUiState, viewModel: AppViewModel) {
    val profile = state.profile
    val combos = remember(state.calculateResult) {
        state.calculateResult?.wishes.orEmpty().flatMap { wish ->
            wish.equivalents.filter { it.count > 0 }.map { wish to it }
        }
    }
    var shuffleIndex by rememberSaveable { mutableIntStateOf(0) }
    val defaultWish = state.wishes.firstOrNull { it.id == profile?.activeWishId } ?: state.wishes.firstOrNull()
    val selectedExpense = state.expenses.firstOrNull { it.id == profile?.favoriteExpenseId }
    val activePair = if (combos.isEmpty()) null else {
        val matching = combos.firstOrNull { (wish, equivalent) ->
            wish.wishTitle == defaultWish?.title && (selectedExpense == null || equivalent.expenseTitle == selectedExpense.title)
        } ?: combos.firstOrNull { it.first.wishTitle == defaultWish?.title }
        matching ?: combos[shuffleIndex.mod(combos.size)]
    }
    val heroPair = if (shuffleIndex > 0 && combos.isNotEmpty()) combos[shuffleIndex.mod(combos.size)] else activePair
    val summary = state.calculateResult?.summary
    val income = convertToBase(profile?.salary ?: 0.0, profile?.salaryCurrency ?: "RUB", state.displayCurrency, state.rates)
    val cushion = convertToBase(profile?.cushion ?: 0.0, profile?.cushionCurrency ?: "RUB", state.displayCurrency, state.rates)
    val monthlyOut = summary?.totalMonthly ?: 0.0
    val monthlyBalance = income - monthlyOut
    val heroWish = heroPair?.first
    val heroEquivalent = heroPair?.second
    val monthsLeft = if (heroWish != null && monthlyBalance > 0) {
        ceil(((heroWish.wishPriceBase - cushion).coerceAtLeast(0.0)) / monthlyBalance).toInt()
    } else null

    Column(Modifier.fillMaxSize().background(Surface)) {
        AppHeader(
            title = "Могу Позволить",
            action = {
                IconButton(onClick = { viewModel.navigate(AppScreen.SETTINGS) }) {
                    Icon(Icons.Rounded.Settings, contentDescription = "Настройки", tint = Ink)
                }
            },
        )
        Column(
            Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(bottom = 24.dp),
            verticalArrangement = Arrangement.spacedBy(18.dp),
        ) {
            Column(Modifier.padding(horizontal = 22.dp).padding(top = 16.dp)) {
                Text("Привет, ${profile?.nickname?.ifBlank { state.session?.nickname } ?: state.session?.nickname.orEmpty()}!", fontSize = 22.sp, fontWeight = FontWeight.ExtraBold, color = Ink)
                Text("Посмотри на свои деньги по-новому", color = Muted, fontSize = 14.sp)
            }

            OrangeGoalCard(
                wish = heroWish,
                equivalent = heroEquivalent,
                displayCurrency = state.displayCurrency,
                onShuffle = {
                    if (combos.size > 1) {
                        val current = if (shuffleIndex == 0) activePair else combos[shuffleIndex.mod(combos.size)]
                        val next = (0 until combos.size).map { (shuffleIndex + it + 1).mod(combos.size) }
                            .firstOrNull { combos[it] != current } ?: (shuffleIndex + 1).mod(combos.size)
                        shuffleIndex = next
                    }
                },
                canShuffle = combos.size > 1,
                isShuffled = shuffleIndex > 0,
                onRestore = { shuffleIndex = 0 },
            )

            SectionCard(Modifier.padding(horizontal = 18.dp)) {
                Row(verticalAlignment = Alignment.CenterVertically) {
                    Icon(Icons.Rounded.AccountBalanceWallet, contentDescription = null, tint = Orange)
                    Text("  Финансовая картина", fontWeight = FontWeight.ExtraBold, fontSize = 17.sp)
                }
                Spacer(Modifier.height(14.dp))
                FinanceMetric("Доход в месяц", formatMoney(income, state.displayCurrency))
                FinanceMetric("Регулярные траты", formatMoney(monthlyOut, state.displayCurrency))
                FinanceMetric(
                    "Остаётся после трат",
                    formatMoney(monthlyBalance, state.displayCurrency),
                    valueColor = if (monthlyBalance >= 0) Green else Color(0xFFDC2626),
                )
                if (cushion > 0) FinanceMetric("Финансовая подушка", formatMoney(cushion, state.displayCurrency))
                if (monthsLeft != null) {
                    Spacer(Modifier.height(10.dp))
                    Row(Modifier.fillMaxWidth().clip(RoundedCornerShape(12.dp)).background(Paper).padding(12.dp), verticalAlignment = Alignment.CenterVertically) {
                        Icon(Icons.Rounded.Lightbulb, contentDescription = null, tint = Orange)
                        Text("  До цели «${heroWish?.wishTitle}» примерно $monthsLeft мес.", fontSize = 13.sp, fontWeight = FontWeight.Bold, color = Ink)
                    }
                }
            }

            Column(Modifier.padding(horizontal = 22.dp)) {
                Text("Что будем делать?", fontSize = 18.sp, fontWeight = FontWeight.ExtraBold, color = Ink)
                Spacer(Modifier.height(10.dp))
                Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                    ActionTile("Цели", "Планируй покупки", "🎯", Orange, Modifier.weight(1f)) { viewModel.navigate(AppScreen.WISHES) }
                    ActionTile("Траты", "Смотри расходы", "☕", Blue, Modifier.weight(1f)) { viewModel.navigate(AppScreen.EXPENSES) }
                }
                Spacer(Modifier.height(10.dp))
                Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                    ActionTile("Калькулятор", "Сравни с тратами", "🧮", Green, Modifier.weight(1f)) { viewModel.navigate(AppScreen.CALCULATOR) }
                    ActionTile("Финансовый аудит", "Найди забытые траты", "🔍", Purple, Modifier.weight(1f)) { viewModel.navigate(AppScreen.AUDIT) }
                }
            }

            if (state.loading) {
                LinearProgressIndicator(Modifier.fillMaxWidth().padding(horizontal = 22.dp), color = Orange)
            }
            if (state.wishes.isEmpty() && !state.loading) {
                Text("Добавь первую цель — и калькулятор покажет, на что уходят деньги.", modifier = Modifier.padding(horizontal = 24.dp), color = Muted, fontSize = 13.sp, lineHeight = 19.sp)
            }
        }
    }
}

@Composable
private fun OrangeGoalCard(
    wish: WishEquivalent?,
    equivalent: Equivalent?,
    displayCurrency: String,
    onShuffle: () -> Unit,
    canShuffle: Boolean,
    isShuffled: Boolean,
    onRestore: () -> Unit,
) {
    Column(
        Modifier.fillMaxWidth().padding(horizontal = 18.dp)
            .clip(RoundedCornerShape(24.dp))
            .background(Brush.linearGradient(listOf(Color(0xFFFF7A3D), Orange, Color(0xFFEF5125))))
            .padding(18.dp),
        verticalArrangement = Arrangement.spacedBy(10.dp),
    ) {
        Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
            Text("МОЁ ЖЕЛАНИЕ", modifier = Modifier.weight(1f), color = Color.White.copy(alpha = .82f), fontSize = 11.sp, fontWeight = FontWeight.Black, letterSpacing = 1.1.sp)
            if (isShuffled) {
                Text("Вернуть", modifier = Modifier.clip(CircleShape).clickable(onClick = onRestore).padding(horizontal = 10.dp, vertical = 6.dp), color = Color.White, fontSize = 12.sp, fontWeight = FontWeight.Bold)
            }
            IconButton(onClick = onShuffle, enabled = canShuffle, modifier = Modifier.size(38.dp)) {
                Icon(Icons.Rounded.Shuffle, contentDescription = "Другой пример", tint = Color.White.copy(alpha = if (canShuffle) 1f else .45f))
            }
        }
        if (wish == null || equivalent == null) {
            Text("Добавь цель и траты", color = Color.White, fontSize = 23.sp, fontWeight = FontWeight.ExtraBold)
            Text("Мы покажем, сколько привычных расходов стоит твоя покупка.", color = Color.White.copy(alpha = .90f), fontSize = 14.sp, lineHeight = 20.sp)
        } else {
            Text(wish.wishTitle, color = Color.White, fontSize = 21.sp, fontWeight = FontWeight.ExtraBold, maxLines = 2, overflow = TextOverflow.Ellipsis)
            Text(formatMoney(wish.wishPrice, wish.wishCurrency), color = Color.White.copy(alpha = .92f), fontSize = 15.sp, fontWeight = FontWeight.Bold)
            Row(Modifier.fillMaxWidth().clip(RoundedCornerShape(18.dp)).background(Color.White.copy(alpha = .16f)).padding(14.dp), verticalAlignment = Alignment.CenterVertically) {
                Column(Modifier.weight(1f)) {
                    Text("ЭТО ПРИМЕРНО", color = Color.White.copy(alpha = .82f), fontSize = 10.sp, fontWeight = FontWeight.Black, letterSpacing = .8.sp)
                    Spacer(Modifier.height(3.dp))
                    Text(equivalent.expenseTitle, color = Color.White, fontSize = 16.sp, fontWeight = FontWeight.ExtraBold, maxLines = 2, overflow = TextOverflow.Ellipsis)
                    Text(formatMoney(equivalent.expensePrice, equivalent.expenseCurrency), color = Color.White.copy(alpha = .9f), fontSize = 13.sp)
                }
                Text("× ${equivalent.count}", color = Color.White, fontSize = 26.sp, fontWeight = FontWeight.Black)
            }
            Text("${equivalent.count} ${pluralize(equivalent.count, "раз", "раза", "раз")} можно оплатить вместо покупки", color = Color.White.copy(alpha = .9f), fontSize = 12.sp)
        }
    }
}

@Composable
fun FinanceMetric(label: String, value: String, valueColor: Color = Ink) {
    Row(Modifier.fillMaxWidth().padding(vertical = 6.dp), verticalAlignment = Alignment.CenterVertically) {
        Text(label, modifier = Modifier.weight(1f), color = Muted, fontSize = 13.sp)
        Text(value, color = valueColor, fontSize = 14.sp, fontWeight = FontWeight.Bold)
    }
}

@Composable
private fun ActionTile(title: String, subtitle: String, emoji: String, accent: Color, modifier: Modifier = Modifier, onClick: () -> Unit) {
    Card(
        modifier = modifier.height(116.dp).clickable(onClick = onClick),
        shape = RoundedCornerShape(18.dp),
        colors = CardDefaults.cardColors(containerColor = Paper),
        border = androidx.compose.foundation.BorderStroke(1.dp, Divider.copy(alpha = .75f)),
    ) {
        Column(Modifier.fillMaxSize().padding(13.dp), verticalArrangement = Arrangement.SpaceBetween) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Box(Modifier.size(30.dp).clip(CircleShape).background(accent.copy(alpha = .13f)), contentAlignment = Alignment.Center) {
                    Text(emoji, fontSize = 17.sp)
                }
                Spacer(Modifier.weight(1f))
                Icon(Icons.Rounded.ExpandMore, contentDescription = null, tint = Muted)
            }
            Column {
                Text(title, color = Ink, fontSize = 14.sp, fontWeight = FontWeight.ExtraBold, maxLines = 1, overflow = TextOverflow.Ellipsis)
                Text(subtitle, color = Muted, fontSize = 11.sp, maxLines = 1, overflow = TextOverflow.Ellipsis)
            }
        }
    }
}
