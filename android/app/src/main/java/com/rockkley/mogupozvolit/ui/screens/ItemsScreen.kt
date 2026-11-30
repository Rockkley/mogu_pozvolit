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
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Add
import androidx.compose.material.icons.rounded.DeleteOutline
import androidx.compose.material.icons.rounded.Edit
import androidx.compose.material.icons.rounded.FilterAlt
import androidx.compose.material.icons.rounded.Star
import androidx.compose.material.icons.rounded.StarOutline
import androidx.compose.material.icons.rounded.SwapVert
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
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
import com.rockkley.mogupozvolit.data.model.Item
import com.rockkley.mogupozvolit.ui.AppScreen
import com.rockkley.mogupozvolit.ui.AppUiState
import com.rockkley.mogupozvolit.ui.AppViewModel
import com.rockkley.mogupozvolit.ui.theme.Divider
import com.rockkley.mogupozvolit.ui.theme.Ink
import com.rockkley.mogupozvolit.ui.theme.Muted
import com.rockkley.mogupozvolit.ui.theme.Orange
import com.rockkley.mogupozvolit.ui.theme.Paper
import com.rockkley.mogupozvolit.ui.theme.Surface

private const val ITEMS_PER_PAGE = 6

@Composable
fun ItemsScreen(state: AppUiState, viewModel: AppViewModel, collection: String) {
    val isWish = collection == "wishes"
    val items = if (isWish) state.wishes else state.expenses
    val activeId = if (isWish) state.profile?.activeWishId else state.profile?.favoriteExpenseId
    val availableCategories = remember(items, isWish) { items.map { it.category }.filter(String::isNotBlank).distinct().sorted() }
    var categoryFilter by rememberSaveable(collection) { mutableStateOf("") }
    var ascending by rememberSaveable(collection) { mutableStateOf(false) }
    var page by rememberSaveable(collection) { mutableIntStateOf(0) }
    var showEditor by rememberSaveable(collection) { mutableStateOf(false) }
    var editingItem by remember { mutableStateOf<Item?>(null) }
    var deleteItem by remember { mutableStateOf<Item?>(null) }

    val filtered = remember(items, categoryFilter, ascending) {
        items.filter { categoryFilter.isBlank() || it.category == categoryFilter }
            .sortedWith(if (ascending) compareBy<Item> { it.price } else compareByDescending { it.price })
    }
    val pages = maxOf(1, (filtered.size + ITEMS_PER_PAGE - 1) / ITEMS_PER_PAGE)
    val safePage = page.coerceIn(0, pages - 1)
    val visible = filtered.drop(safePage * ITEMS_PER_PAGE).take(ITEMS_PER_PAGE)

    Column(Modifier.fillMaxSize().background(Surface)) {
        AppHeader(
            title = if (isWish) "Цели" else "Траты",
            onBack = { viewModel.navigate(AppScreen.HOME) },
            action = {
                IconButton(onClick = { editingItem = null; showEditor = true }) {
                    Icon(Icons.Rounded.Add, contentDescription = if (isWish) "Добавить цель" else "Добавить трату", tint = Orange)
                }
            },
        )
        if (state.loading) LinearProgressIndicator(Modifier.fillMaxWidth(), color = Orange)
        if (items.isEmpty() && !state.loading) {
            EmptyList(isWish, onAdd = { editingItem = null; showEditor = true })
        } else {
            Column(Modifier.fillMaxWidth().padding(horizontal = 20.dp, vertical = 12.dp)) {
                Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    Text(
                        when {
                            isWish -> "Все цели"
                            categoryFilter.isNotBlank() -> "${categoryEmoji(categoryFilter)} ${categoryName(categoryFilter)}"
                            else -> "Все траты"
                        },
                        modifier = Modifier.weight(1f),
                        fontSize = 18.sp,
                        fontWeight = FontWeight.ExtraBold,
                        color = Ink,
                    )
                    if (availableCategories.size > 1 && !isWish) {
                        CategoryFilterButton(
                            category = categoryFilter,
                            categories = listOf("" to "Все категории") + availableCategories.map { it to "${categoryEmoji(it)} ${categoryName(it)}" },
                            onSelect = { categoryFilter = it; page = 0 },
                        )
                    }
                    if (filtered.size > 1) {
                        IconButton(onClick = { ascending = !ascending; page = 0 }) {
                            Icon(Icons.Rounded.SwapVert, contentDescription = "Изменить сортировку", tint = if (ascending) Orange else Muted)
                        }
                    }
                }
                Text("${filtered.size} ${pluralize(filtered.size, "запись", "записи", "записей")}", color = Muted, fontSize = 12.sp)
            }
            LazyColumn(
                modifier = Modifier.weight(1f),
                contentPadding = androidx.compose.foundation.layout.PaddingValues(horizontal = 18.dp, vertical = 4.dp),
                verticalArrangement = Arrangement.spacedBy(9.dp),
            ) {
                items(visible, key = { it.id }) { item ->
                    ItemRow(
                        item = item,
                        isWish = isWish,
                        isActive = item.id == activeId,
                        busy = state.busy,
                        onSelect = { if (isWish) viewModel.selectWish(item.id) else viewModel.selectExpense(item.id) },
                        onEdit = { editingItem = item; showEditor = true },
                        onDelete = { deleteItem = item },
                    )
                }
            }
            Row(Modifier.fillMaxWidth().padding(horizontal = 20.dp, vertical = 12.dp), horizontalArrangement = Arrangement.SpaceBetween, verticalAlignment = Alignment.CenterVertically) {
                TextButton(onClick = { page = (safePage - 1).coerceAtLeast(0) }, enabled = safePage > 0) { Text("Назад") }
                Text("${safePage + 1} / $pages", color = Muted, fontSize = 13.sp)
                TextButton(onClick = { page = (safePage + 1).coerceAtMost(pages - 1) }, enabled = safePage < pages - 1) { Text("Дальше") }
            }
        }
    }

    if (showEditor) {
        ItemEditorDialog(
            state = state,
            collection = collection,
            item = editingItem,
            onDismiss = { showEditor = false },
            onSave = { kind, oldItem, payload ->
                viewModel.saveItem(kind, oldItem, payload)
                showEditor = false
            },
        )
    }
    deleteItem?.let { item ->
        DeleteConfirmationDialog(item, onCancel = { deleteItem = null }, onConfirm = {
            deleteItem = null
            viewModel.deleteItem(collection, item)
        })
    }
}

@Composable
private fun ItemRow(
    item: Item,
    isWish: Boolean,
    isActive: Boolean,
    busy: Boolean,
    onSelect: () -> Unit,
    onEdit: () -> Unit,
    onDelete: () -> Unit,
) {
    Card(
        modifier = Modifier.fillMaxWidth().clickable(enabled = !busy, onClick = onSelect),
        shape = RoundedCornerShape(18.dp),
        colors = CardDefaults.cardColors(containerColor = if (isActive) Color(0xFFFFF5EF) else Paper),
        border = androidx.compose.foundation.BorderStroke(1.dp, if (isActive) Orange.copy(alpha = .55f) else Divider.copy(alpha = .6f)),
    ) {
        Row(Modifier.fillMaxWidth().padding(start = 14.dp, top = 12.dp, end = 8.dp, bottom = 12.dp), verticalAlignment = Alignment.CenterVertically) {
            Box(Modifier.size(40.dp).clip(CircleShape).background(if (isWish) Orange.copy(alpha = .12f) else Color(0xFFEAF2FC)), contentAlignment = Alignment.Center) {
                Text(if (isWish) "🎯" else categoryEmoji(item.category), fontSize = 19.sp)
            }
            Column(Modifier.weight(1f).padding(horizontal = 12.dp)) {
                Text(item.title, color = Ink, fontSize = 14.sp, fontWeight = FontWeight.ExtraBold, maxLines = 1, overflow = TextOverflow.Ellipsis)
                val details = if (isWish) "Цель" else listOfNotNull(
                    item.category.takeIf(String::isNotBlank)?.let(::categoryName),
                    if (item.expenseKind == "recurring") periodName(item.period, item.periodDays) else "Разовая трата",
                ).joinToString(" · ")
                Text(details, color = Muted, fontSize = 11.sp, maxLines = 1, overflow = TextOverflow.Ellipsis)
                Spacer(Modifier.height(3.dp))
                Text(formatMoney(item.price, item.currency), color = Ink, fontSize = 14.sp, fontWeight = FontWeight.Bold)
            }
            IconButton(onClick = onSelect, enabled = !busy, modifier = Modifier.size(38.dp)) {
                Icon(if (isActive) Icons.Rounded.Star else Icons.Rounded.StarOutline, contentDescription = if (isWish) "Выбрать цель" else "Выбрать любимую трату", tint = if (isActive) Orange else Muted)
            }
            IconButton(onClick = onEdit, enabled = !busy, modifier = Modifier.size(38.dp)) {
                Icon(Icons.Rounded.Edit, contentDescription = "Изменить", tint = Muted)
            }
            IconButton(onClick = onDelete, enabled = !busy, modifier = Modifier.size(38.dp)) {
                Icon(Icons.Rounded.DeleteOutline, contentDescription = "Удалить", tint = Color(0xFFB45348))
            }
        }
    }
}

@Composable
private fun EmptyList(isWish: Boolean, onAdd: () -> Unit) {
    Column(Modifier.fillMaxSize().padding(36.dp), horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.Center) {
        Text(if (isWish) "🎯" else "☕", fontSize = 44.sp)
        Spacer(Modifier.height(12.dp))
        Text(if (isWish) "Целей пока нет" else "Трат пока нет", fontSize = 20.sp, fontWeight = FontWeight.ExtraBold, color = Ink)
        Spacer(Modifier.height(6.dp))
        Text(if (isWish) "Добавь желание, на которое хочется копить." else "Добавь ежедневные и регулярные расходы.", color = Muted, fontSize = 14.sp)
        Spacer(Modifier.height(18.dp))
        androidx.compose.material3.Button(onClick = onAdd, colors = androidx.compose.material3.ButtonDefaults.buttonColors(containerColor = Orange)) {
            Text(if (isWish) "Добавить цель" else "Добавить трату")
        }
    }
}

@Composable
private fun CategoryFilterButton(
    category: String,
    categories: List<Pair<String, String>>,
    onSelect: (String) -> Unit,
) {
    var expanded by rememberSaveable { mutableStateOf(false) }
    Box {
        IconButton(onClick = { expanded = true }) {
            Icon(Icons.Rounded.FilterAlt, contentDescription = "Фильтр по категориям", tint = if (category.isBlank()) Muted else Orange)
        }
        androidx.compose.material3.DropdownMenu(expanded, { expanded = false }) {
            categories.forEach { (value, label) ->
                androidx.compose.material3.DropdownMenuItem(text = { Text(label) }, onClick = { expanded = false; onSelect(value) })
            }
        }
    }
}
