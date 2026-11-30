package com.rockkley.mogupozvolit.data

import java.util.concurrent.atomic.AtomicReference
import okhttp3.Interceptor
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import retrofit2.Retrofit
import retrofit2.converter.kotlinx.serialization.asConverterFactory

class ApiClient {
    private val token = AtomicReference("")

    private val authInterceptor = Interceptor { chain ->
        val request = chain.request().newBuilder()
            .header("Accept", "application/json")
        token.get().takeIf(String::isNotBlank)?.let { request.header("Authorization", "Bearer $it") }
        chain.proceed(request.build())
    }

    private val http = OkHttpClient.Builder()
        .addInterceptor(authInterceptor)
        .connectTimeout(java.time.Duration.ofSeconds(20))
        .readTimeout(java.time.Duration.ofSeconds(30))
        .writeTimeout(java.time.Duration.ofSeconds(30))
        .build()

    val service: ApiService = Retrofit.Builder()
        .baseUrl("https://placeholder.invalid/")
        .client(http)
        .addConverterFactory(AppJson.asConverterFactory("application/json".toMediaType()))
        .build()
        .create(ApiService::class.java)

    fun setToken(value: String?) {
        token.set(value.orEmpty())
    }
}
