package com.rockkley.mogupozvolit

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.lifecycle.viewmodel.compose.viewModel
import com.rockkley.mogupozvolit.ui.AppRoot
import com.rockkley.mogupozvolit.ui.theme.MoguTheme

class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableEdgeToEdge()
        val factory = (application as MoguApplication).container.viewModelFactory
        setContent {
            MoguTheme {
                val appViewModel = viewModel<com.rockkley.mogupozvolit.ui.AppViewModel>(factory = factory)
                AppRoot(appViewModel)
            }
        }
    }
}
