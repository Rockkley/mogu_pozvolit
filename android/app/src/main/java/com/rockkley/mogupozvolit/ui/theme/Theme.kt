package com.rockkley.mogupozvolit.ui.theme

import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.ui.graphics.Color

val Paper = Color(0xFFF7F4EF)
val Surface = Color(0xFFFFFFFF)
val Ink = Color(0xFF1C1917)
val Muted = Color(0xFF78716C)
val Divider = Color(0xFFD6D0C8)
val Orange = Color(0xFFFF672E)
val Green = Color(0xFF16A34A)
val Red = Color(0xFFDC2626)
val Purple = Color(0xFF7C3AED)
val Blue = Color(0xFF3577CC)

private val Colors = lightColorScheme(
    primary = Orange,
    onPrimary = Color.White,
    secondary = Ink,
    onSecondary = Color.White,
    background = Paper,
    onBackground = Ink,
    surface = Surface,
    onSurface = Ink,
    error = Red,
    onError = Color.White,
    outline = Divider,
)

@Composable
fun MoguTheme(content: @Composable () -> Unit) {
    MaterialTheme(
        colorScheme = Colors,
        typography = MaterialTheme.typography,
        content = content,
    )
}
