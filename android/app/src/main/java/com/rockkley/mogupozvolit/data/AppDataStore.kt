package com.rockkley.mogupozvolit.data

import android.content.Context
import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyProperties
import android.util.Base64
import androidx.datastore.preferences.core.edit
import androidx.datastore.preferences.core.stringPreferencesKey
import androidx.datastore.preferences.preferencesDataStore
import com.rockkley.mogupozvolit.data.model.AuthSession
import java.security.KeyStore
import javax.crypto.Cipher
import javax.crypto.KeyGenerator
import javax.crypto.SecretKey
import javax.crypto.spec.GCMParameterSpec
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.map
import kotlinx.serialization.encodeToString
import kotlinx.serialization.json.Json

private val Context.appPreferences by preferencesDataStore(name = "mogu_preferences")

/** Stores ordinary app preferences in DataStore and the session as AES-GCM ciphertext. */
class AppDataStore(context: Context) {
    private val store = context.applicationContext.appPreferences

    val serverOrigin: Flow<String> = store.data.map { it[SERVER_ORIGIN].orEmpty() }
    val defaultCurrency: Flow<String> = store.data.map { it[DEFAULT_CURRENCY] ?: "RUB" }
    val session: Flow<AuthSession?> = store.data.map { values ->
        values[SESSION_CIPHER]?.let { encrypted ->
            runCatching { AppJson.decodeFromString<AuthSession>(SessionCipher.decrypt(encrypted)) }
                .getOrNull()
        }
    }

    suspend fun saveServerOrigin(origin: String) {
        store.edit { it[SERVER_ORIGIN] = origin }
    }

    suspend fun saveDefaultCurrency(currency: String) {
        store.edit { it[DEFAULT_CURRENCY] = currency }
    }

    suspend fun saveSession(session: AuthSession) {
        val encoded = AppJson.encodeToString(session)
        store.edit { it[SESSION_CIPHER] = SessionCipher.encrypt(encoded) }
    }

    suspend fun clearSession() {
        store.edit { it.remove(SESSION_CIPHER) }
    }

    private companion object {
        val SERVER_ORIGIN = stringPreferencesKey("server_origin")
        val DEFAULT_CURRENCY = stringPreferencesKey("default_currency")
        val SESSION_CIPHER = stringPreferencesKey("session_cipher")
    }
}

private object SessionCipher {
    private const val KEY_ALIAS = "mogu.session.v1"
    private const val TRANSFORMATION = "AES/GCM/NoPadding"

    fun encrypt(value: String): String {
        val cipher = Cipher.getInstance(TRANSFORMATION)
        cipher.init(Cipher.ENCRYPT_MODE, getOrCreateKey())
        val iv = cipher.iv
        val encrypted = cipher.doFinal(value.toByteArray(Charsets.UTF_8))
        val combined = ByteArray(1 + iv.size + encrypted.size)
        combined[0] = iv.size.toByte()
        iv.copyInto(combined, destinationOffset = 1)
        encrypted.copyInto(combined, destinationOffset = 1 + iv.size)
        return Base64.encodeToString(combined, Base64.NO_WRAP)
    }

    fun decrypt(value: String): String {
        val combined = Base64.decode(value, Base64.NO_WRAP)
        require(combined.isNotEmpty()) { "Stored session is empty" }
        val ivSize = combined[0].toInt() and 0xff
        require(ivSize in 12..16 && combined.size > 1 + ivSize) { "Stored session is invalid" }
        val iv = combined.copyOfRange(1, 1 + ivSize)
        val ciphertext = combined.copyOfRange(1 + ivSize, combined.size)
        val cipher = Cipher.getInstance(TRANSFORMATION)
        cipher.init(Cipher.DECRYPT_MODE, getOrCreateKey(), GCMParameterSpec(128, iv))
        return cipher.doFinal(ciphertext).toString(Charsets.UTF_8)
    }

    private fun getOrCreateKey(): SecretKey {
        val keyStore = KeyStore.getInstance("AndroidKeyStore").apply { load(null) }
        (keyStore.getKey(KEY_ALIAS, null) as? SecretKey)?.let { return it }

        val generator = KeyGenerator.getInstance(KeyProperties.KEY_ALGORITHM_AES, "AndroidKeyStore")
        generator.init(
            KeyGenParameterSpec.Builder(
                KEY_ALIAS,
                KeyProperties.PURPOSE_ENCRYPT or KeyProperties.PURPOSE_DECRYPT,
            )
                .setBlockModes(KeyProperties.BLOCK_MODE_GCM)
                .setEncryptionPaddings(KeyProperties.ENCRYPTION_PADDING_NONE)
                .setKeySize(256)
                .setRandomizedEncryptionRequired(true)
                .build(),
        )
        return generator.generateKey()
    }
}

internal val AppJson = Json {
    ignoreUnknownKeys = true
    explicitNulls = false
}
