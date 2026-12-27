package net.clonet.gateway

import android.content.Context
import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyProperties
import android.util.Base64
import java.nio.ByteBuffer
import java.security.GeneralSecurityException
import java.security.KeyStore
import javax.crypto.Cipher
import javax.crypto.KeyGenerator
import javax.crypto.SecretKey
import javax.crypto.spec.GCMParameterSpec

/** Stores the bearer credential as AES-GCM ciphertext; its non-exportable key lives in Android Keystore. */
class GatewayCredentialStore(context: Context) {
    private val preferences = context.applicationContext.getSharedPreferences(PREFERENCES_NAME, Context.MODE_PRIVATE)

    @Synchronized
    fun store(credential: String) {
        require(credential.isNotBlank()) { "Gateway credential is required" }
        require(!credential.any(Char::isWhitespace)) { "Gateway credential must not contain whitespace" }
        val cipher = Cipher.getInstance(TRANSFORMATION)
        cipher.init(Cipher.ENCRYPT_MODE, getOrCreateKey())
        val encrypted = cipher.doFinal(credential.toByteArray(Charsets.UTF_8))
        val payload = ByteBuffer.allocate(cipher.iv.size + encrypted.size).put(cipher.iv).put(encrypted).array()
        check(preferences.edit().putString(CREDENTIAL_KEY, Base64.encodeToString(payload, Base64.NO_WRAP)).commit()) {
            "Unable to persist gateway credential"
        }
    }

    @Synchronized
    fun read(): String? {
        val encoded = preferences.getString(CREDENTIAL_KEY, null) ?: return null
        return try {
            val payload = Base64.decode(encoded, Base64.NO_WRAP)
            require(payload.size > GCM_IV_BYTES) { "Stored gateway credential is malformed" }
            val buffer = ByteBuffer.wrap(payload)
            val iv = ByteArray(GCM_IV_BYTES).also(buffer::get)
            val ciphertext = ByteArray(buffer.remaining()).also(buffer::get)
            val cipher = Cipher.getInstance(TRANSFORMATION)
            cipher.init(Cipher.DECRYPT_MODE, getExistingKey(), GCMParameterSpec(GCM_TAG_BITS, iv))
            String(cipher.doFinal(ciphertext), Charsets.UTF_8)
        } catch (failure: Exception) {
            clear()
            throw IllegalStateException("Stored gateway credential is unavailable; re-enrollment is required", failure)
        }
    }

    @Synchronized
    fun clear() {
        check(preferences.edit().remove(CREDENTIAL_KEY).commit()) { "Unable to clear stored gateway credential" }
        val keyStore = loadKeyStore()
        if (keyStore.containsAlias(KEY_ALIAS)) keyStore.deleteEntry(KEY_ALIAS)
    }

    private fun getExistingKey(): SecretKey {
        val key = loadKeyStore().getKey(KEY_ALIAS, null)
        return key as? SecretKey ?: throw GeneralSecurityException("Gateway credential key is missing")
    }

    private fun getOrCreateKey(): SecretKey {
        val keyStore = loadKeyStore()
        (keyStore.getKey(KEY_ALIAS, null) as? SecretKey)?.let { return it }
        val generator = KeyGenerator.getInstance(KeyProperties.KEY_ALGORITHM_AES, ANDROID_KEYSTORE)
        generator.init(
            KeyGenParameterSpec.Builder(
                KEY_ALIAS,
                KeyProperties.PURPOSE_ENCRYPT or KeyProperties.PURPOSE_DECRYPT,
            )
                .setBlockModes(KeyProperties.BLOCK_MODE_GCM)
                .setEncryptionPaddings(KeyProperties.ENCRYPTION_PADDING_NONE)
                .setRandomizedEncryptionRequired(true)
                .setKeySize(256)
                .build(),
        )
        return generator.generateKey()
    }

    private fun loadKeyStore(): KeyStore = KeyStore.getInstance(ANDROID_KEYSTORE).apply { load(null) }

    private companion object {
        const val ANDROID_KEYSTORE = "AndroidKeyStore"
        const val KEY_ALIAS = "clonet.gateway.device-credential.v1"
        const val PREFERENCES_NAME = "clonet_gateway_secure"
        const val CREDENTIAL_KEY = "encrypted_device_credential"
        const val TRANSFORMATION = "AES/GCM/NoPadding"
        const val GCM_IV_BYTES = 12
        const val GCM_TAG_BITS = 128
    }
}
