package com.rockkley.mogupozvolit

import android.app.Application
import android.content.Context
import androidx.lifecycle.ViewModel
import androidx.lifecycle.ViewModelProvider
import com.rockkley.mogupozvolit.data.ApiClient
import com.rockkley.mogupozvolit.data.AppDataStore
import com.rockkley.mogupozvolit.data.AppRepository
import com.rockkley.mogupozvolit.ui.AppViewModel

class MoguApplication : Application() {
    lateinit var container: AppContainer
        private set

    override fun onCreate() {
        super.onCreate()
        container = AppContainer(this)
    }
}

class AppContainer(context: Context) {
    private val dataStore = AppDataStore(context)
    private val apiClient = ApiClient()
    private val repository = AppRepository(apiClient.service)

    val viewModelFactory: ViewModelProvider.Factory = object : ViewModelProvider.Factory {
        @Suppress("UNCHECKED_CAST")
        override fun <T : ViewModel> create(modelClass: Class<T>): T {
            if (!modelClass.isAssignableFrom(AppViewModel::class.java)) {
                throw IllegalArgumentException("Unknown ViewModel: ${modelClass.name}")
            }
            return AppViewModel(dataStore, apiClient, repository) as T
        }
    }
}
