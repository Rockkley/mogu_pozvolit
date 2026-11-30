package com.rockkley.mogupozvolit.ui

import android.annotation.SuppressLint
import android.webkit.JavascriptInterface
import android.webkit.WebChromeClient
import android.webkit.WebResourceRequest
import android.webkit.WebView
import android.webkit.WebViewClient
import androidx.activity.compose.BackHandler
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.ArrowBack
import androidx.compose.material.icons.rounded.Lock
import androidx.compose.material.icons.rounded.Settings
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Scaffold
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.compose.ui.viewinterop.AndroidView
import com.rockkley.mogupozvolit.data.AppJson
import com.rockkley.mogupozvolit.data.model.TelegramAuthPayload
import com.rockkley.mogupozvolit.ui.screens.AuditScreen
import com.rockkley.mogupozvolit.ui.screens.CalculatorScreen
import com.rockkley.mogupozvolit.ui.screens.HomeScreen
import com.rockkley.mogupozvolit.ui.screens.ItemsScreen
import com.rockkley.mogupozvolit.ui.screens.SettingsScreen
import com.rockkley.mogupozvolit.ui.theme.Ink
import com.rockkley.mogupozvolit.ui.theme.MoguTheme
import com.rockkley.mogupozvolit.ui.theme.Orange
import com.rockkley.mogupozvolit.ui.theme.Paper
import com.rockkley.mogupozvolit.ui.theme.Surface
import java.util.concurrent.atomic.AtomicBoolean
import kotlinx.coroutines.launch
import kotlinx.serialization.decodeFromString

@Composable
fun AppRoot(viewModel: AppViewModel) {
    val state by viewModel.state.collectAsState()
    val snackbar = remember { SnackbarHostState() }
    val scope = rememberCoroutineScope()
    var telegramMode by rememberSaveable { mutableStateOf("") }
    var showTelegram by rememberSaveable { mutableStateOf(false) }

    LaunchedEffect(state.notice) {
        state.notice?.let { notice ->
            scope.launch { snackbar.showSnackbar(notice.text) }
            viewModel.consumeNotice()
        }
    }

    BackHandler(enabled = state.session != null && state.screen != AppScreen.HOME && state.screen != AppScreen.SERVER_SETUP) {
        viewModel.navigate(AppScreen.HOME)
    }

    Scaffold(
        containerColor = Paper,
        snackbarHost = { SnackbarHost(snackbar) },
    ) { insets ->
        Box(
            modifier = Modifier
                .fillMaxSize()
                .padding(insets)
                .background(Paper),
            contentAlignment = Alignment.TopCenter,
        ) {
            when {
                state.starting -> LoadingScreen()
                state.serverOrigin.isBlank() || state.screen == AppScreen.SERVER_SETUP -> ServerSetupScreen(
                    initialOrigin = state.serverOrigin,
                    hasSession = state.session != null,
                    onSave = viewModel::saveServerOrigin,
                    onCancel = { viewModel.navigate(AppScreen.SETTINGS) },
                )
                state.session == null -> AuthScreen(
                    state = state,
                    onLogin = viewModel::login,
                    onRegister = viewModel::register,
                    onResetPassword = viewModel::resetPassword,
                    onTelegram = {
                        telegramMode = "login"
                        showTelegram = true
                    },
                    onChangeServer = { viewModel.navigate(AppScreen.SERVER_SETUP) },
                    onMessage = viewModel::notify,
                )
                else -> when (state.screen) {
                    AppScreen.HOME -> HomeScreen(state, viewModel)
                    AppScreen.WISHES -> ItemsScreen(state, viewModel, "wishes")
                    AppScreen.EXPENSES -> ItemsScreen(state, viewModel, "expenses")
                    AppScreen.CALCULATOR -> CalculatorScreen(state, viewModel)
                    AppScreen.AUDIT -> AuditScreen(state, viewModel)
                    AppScreen.SETTINGS -> SettingsScreen(
                        state = state,
                        viewModel = viewModel,
                        onTelegramLink = {
                            telegramMode = "link"
                            showTelegram = true
                        },
                    )
                    AppScreen.SERVER_SETUP -> Unit
                    AppScreen.AUTH -> Unit
                }
            }
        }
    }

    if (showTelegram) {
        TelegramLoginDialog(
            origin = state.serverOrigin,
            botUsername = state.telegramConfig.telegramBotUsername,
            onDismiss = { showTelegram = false },
            onPayload = { payload ->
                showTelegram = false
                if (telegramMode == "link") viewModel.linkTelegram(payload) else viewModel.telegramLogin(payload)
            },
            onError = { message -> viewModel.notify(message, true) },
        )
    }
}

@Composable
private fun LoadingScreen() {
    Box(Modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
        CircularProgressIndicator(color = Orange)
    }
}

@Composable
private fun ServerSetupScreen(
    initialOrigin: String,
    hasSession: Boolean,
    onSave: (String) -> Unit,
    onCancel: () -> Unit,
) {
    var origin by rememberSaveable(initialOrigin) { mutableStateOf(initialOrigin) }
    Column(
        modifier = Modifier
            .fillMaxSize()
            .widthIn(max = 500.dp)
            .background(Surface)
            .verticalScroll(rememberScrollState())
            .padding(horizontal = 28.dp, vertical = 40.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        if (hasSession) {
            IconButton(onClick = onCancel, modifier = Modifier.align(Alignment.Start)) {
                Icon(Icons.Rounded.ArrowBack, contentDescription = "Назад")
            }
        }
        Spacer(Modifier.height(42.dp))
        Text("Могу", color = Ink, fontSize = 34.sp, fontWeight = FontWeight.Black, letterSpacing = (-1).sp)
        Text("Позволить", color = Orange, fontSize = 28.sp, fontWeight = FontWeight.Black, letterSpacing = (-1).sp)
        Spacer(Modifier.height(14.dp))
        Text("Ваши желания и реальные расходы", color = Ink, fontSize = 16.sp, fontWeight = FontWeight.SemiBold)
        Spacer(Modifier.height(36.dp))
        Icon(Icons.Rounded.Lock, contentDescription = null, tint = Orange)
        Spacer(Modifier.height(12.dp))
        Text("Подключение к серверу", fontSize = 21.sp, fontWeight = FontWeight.Bold, color = Ink)
        Spacer(Modifier.height(8.dp))
        Text(
            "Введите HTTPS-адрес сайта, которым вы пользуетесь. Приложение будет обращаться к его API через /api.",
            color = androidx.compose.ui.graphics.Color(0xFF78716C),
            fontSize = 14.sp,
            lineHeight = 21.sp,
        )
        Spacer(Modifier.height(18.dp))
        OutlinedTextField(
            value = origin,
            onValueChange = { origin = it },
            modifier = Modifier.fillMaxWidth(),
            label = { Text("Адрес сайта") },
            placeholder = { Text("https://example.com") },
            singleLine = true,
            keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Uri),
        )
        Spacer(Modifier.height(18.dp))
        Button(
            onClick = { onSave(origin) },
            modifier = Modifier.fillMaxWidth().height(54.dp),
            colors = ButtonDefaults.buttonColors(containerColor = Orange),
            contentPadding = PaddingValues(12.dp),
        ) {
            Text("Продолжить", fontWeight = FontWeight.Bold)
        }
        Spacer(Modifier.height(14.dp))
        Text("Адрес сохраняется на устройстве и используется только для соединения с вашим сервером.", color = Color.Gray, fontSize = 12.sp)
    }
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun AuthScreen(
    state: AppUiState,
    onLogin: (String, String) -> Unit,
    onRegister: (String, String, String) -> Unit,
    onResetPassword: (String) -> Unit,
    onTelegram: () -> Unit,
    onChangeServer: () -> Unit,
    onMessage: (String, Boolean) -> Unit,
) {
    var tab by rememberSaveable { mutableStateOf("login") }
    var forgot by rememberSaveable { mutableStateOf(false) }
    var email by rememberSaveable { mutableStateOf("") }
    var nickname by rememberSaveable { mutableStateOf("") }
    var password by rememberSaveable { mutableStateOf("") }
    var confirmPassword by rememberSaveable { mutableStateOf("") }

    Column(
        modifier = Modifier
            .fillMaxSize()
            .widthIn(max = 500.dp)
            .background(Surface)
            .verticalScroll(rememberScrollState())
            .padding(horizontal = 28.dp, vertical = 32.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        Spacer(Modifier.height(18.dp))
        Text("Могу", color = Ink, fontSize = 34.sp, fontWeight = FontWeight.Black, letterSpacing = (-1).sp)
        Text("Позволить", color = Orange, fontSize = 28.sp, fontWeight = FontWeight.Black, letterSpacing = (-1).sp)
        Spacer(Modifier.height(8.dp))
        Text(if (forgot) "Восстановление доступа" else "Тратьте осознанно. Копите на важное.", color = Color(0xFF78716C), fontSize = 14.sp)
        Spacer(Modifier.height(28.dp))

        if (forgot) {
            OutlinedTextField(email, { email = it }, modifier = Modifier.fillMaxWidth(), label = { Text("Email") }, singleLine = true, keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Email))
            Spacer(Modifier.height(14.dp))
            Button(
                onClick = {
                    if (!email.contains('@')) onMessage("Введите корректный email", true) else onResetPassword(email)
                },
                modifier = Modifier.fillMaxWidth().height(52.dp),
                enabled = !state.busy,
                colors = ButtonDefaults.buttonColors(containerColor = Orange),
            ) { Text(if (state.busy) "Отправляем…" else "Отправить письмо", fontWeight = FontWeight.Bold) }
            TextButton(onClick = { forgot = false }) { Text("Вернуться ко входу", color = Orange) }
        } else {
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.spacedBy(10.dp),
            ) {
                Button(
                    onClick = { tab = "login" },
                    modifier = Modifier.weight(1f),
                    colors = ButtonDefaults.buttonColors(containerColor = if (tab == "login") Orange else Color(0xFFF2EEE9)),
                ) { Text("Вход", color = if (tab == "login") Color.White else Ink) }
                Button(
                    onClick = { tab = "register" },
                    modifier = Modifier.weight(1f),
                    colors = ButtonDefaults.buttonColors(containerColor = if (tab == "register") Orange else Color(0xFFF2EEE9)),
                ) { Text("Регистрация", color = if (tab == "register") Color.White else Ink) }
            }
            Spacer(Modifier.height(18.dp))
            if (tab == "register") {
                OutlinedTextField(nickname, { nickname = it.take(50) }, modifier = Modifier.fillMaxWidth(), label = { Text("Имя") }, singleLine = true)
                Spacer(Modifier.height(12.dp))
            }
            OutlinedTextField(email, { email = it }, modifier = Modifier.fillMaxWidth(), label = { Text("Email") }, singleLine = true, keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Email))
            Spacer(Modifier.height(12.dp))
            OutlinedTextField(password, { password = it }, modifier = Modifier.fillMaxWidth(), label = { Text("Пароль") }, singleLine = true, visualTransformation = androidx.compose.ui.text.input.PasswordVisualTransformation(), keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Password))
            if (tab == "register") {
                Spacer(Modifier.height(12.dp))
                OutlinedTextField(confirmPassword, { confirmPassword = it }, modifier = Modifier.fillMaxWidth(), label = { Text("Повторите пароль") }, singleLine = true, visualTransformation = androidx.compose.ui.text.input.PasswordVisualTransformation(), keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Password))
                Spacer(Modifier.height(12.dp))
                Text("Пароль должен содержать не менее 8 символов.", color = Color.Gray, fontSize = 12.sp, modifier = Modifier.align(Alignment.Start))
            }
            Spacer(Modifier.height(18.dp))
            Button(
                onClick = {
                    when {
                        !email.contains('@') -> onMessage("Введите корректный email", true)
                        password.isBlank() -> onMessage("Введите пароль", true)
                        tab == "register" && nickname.isBlank() -> onMessage("Введите имя", true)
                        tab == "register" && password.length < 8 -> onMessage("Пароль должен содержать не менее 8 символов", true)
                        tab == "register" && password != confirmPassword -> onMessage("Пароли не совпадают", true)
                        tab == "register" -> onRegister(nickname, email, password)
                        else -> onLogin(email, password)
                    }
                },
                modifier = Modifier.fillMaxWidth().height(54.dp),
                enabled = !state.busy,
                colors = ButtonDefaults.buttonColors(containerColor = Orange),
            ) {
                Text(
                    when {
                        state.busy -> "Подождите…"
                        tab == "register" -> "Создать аккаунт"
                        else -> "Войти"
                    },
                    fontWeight = FontWeight.Bold,
                )
            }
            if (tab == "login") {
                TextButton(onClick = { forgot = true }) { Text("Забыли пароль?", color = Orange) }
            }
            if (state.telegramConfig.telegramBotUsername.isNotBlank()) {
                Spacer(Modifier.height(6.dp))
                OutlinedButton(onClick = onTelegram, modifier = Modifier.fillMaxWidth().height(52.dp), enabled = !state.busy) {
                    Text("Войти через Telegram", color = Ink, fontWeight = FontWeight.Bold)
                }
            }
        }
        Spacer(Modifier.height(28.dp))
        TextButton(onClick = onChangeServer) {
            Icon(Icons.Rounded.Settings, contentDescription = null, modifier = Modifier.padding(end = 7.dp), tint = Color.Gray)
            Text("Адрес сервера", color = Color.Gray, fontSize = 13.sp)
        }
    }
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun TelegramLoginDialog(
    origin: String,
    botUsername: String,
    onDismiss: () -> Unit,
    onPayload: (TelegramAuthPayload) -> Unit,
    onError: (String) -> Unit,
) {
    val context = LocalContext.current
    val delivered = remember { AtomicBoolean(false) }
    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text("Вход через Telegram") },
        text = {
            if (botUsername.isBlank()) {
                Text("Telegram-авторизация не настроена на сервере.")
            } else {
                AndroidView(
                    modifier = Modifier.fillMaxWidth().height(300.dp),
                    factory = {
                        @SuppressLint("SetJavaScriptEnabled")
                        WebView(context).apply {
                            settings.javaScriptEnabled = true
                            settings.domStorageEnabled = true
                            settings.mixedContentMode = android.webkit.WebSettings.MIXED_CONTENT_NEVER_ALLOW
                            webChromeClient = WebChromeClient()
                            addJavascriptInterface(object {
                                @JavascriptInterface
                                fun auth(json: String) {
                                    if (!delivered.compareAndSet(false, true)) return
                                    runCatching { AppJson.decodeFromString<TelegramAuthPayload>(json) }
                                        .onSuccess { payload -> context.mainExecutor.execute { onPayload(payload) } }
                                        .onFailure { context.mainExecutor.execute { onError("Не удалось прочитать ответ Telegram") } }
                                }
                            }, "AndroidTelegram")
                            val allowedHosts = setOfNotNull(
                                android.net.Uri.parse(origin).host,
                                "telegram.org",
                                "oauth.telegram.org",
                            )
                            webViewClient = object : WebViewClient() {
                                override fun shouldOverrideUrlLoading(view: WebView, request: WebResourceRequest): Boolean {
                                    val host = request.url.host.orEmpty()
                                    return host !in allowedHosts && !host.endsWith(".telegram.org")
                                }
                            }
                            val safeUsername = botUsername.trim().removePrefix("@")
                            val page = """
                                <!doctype html><html><head><meta name="viewport" content="width=device-width,initial-scale=1">
                                <style>body{font:16px sans-serif;background:#fff;margin:0;padding:28px 12px;text-align:center;color:#1c1917}</style>
                                </head><body><p>Подтвердите вход в приложении Telegram</p>
                                <script>function onTelegramAuth(user){AndroidTelegram.auth(JSON.stringify(user));}</script>
                                <script async src="https://telegram.org/js/telegram-widget.js?22"
                                  data-telegram-login="$safeUsername" data-size="large"
                                  data-onauth="onTelegramAuth(user)" data-request-access="write"></script>
                                </body></html>
                            """.trimIndent()
                            loadDataWithBaseURL(origin.trimEnd('/') + "/", page, "text/html", "UTF-8", null)
                        }
                    },
                )
            }
        },
        confirmButton = { TextButton(onClick = onDismiss) { Text("Закрыть", color = Orange) } },
        containerColor = Surface,
    )
}
