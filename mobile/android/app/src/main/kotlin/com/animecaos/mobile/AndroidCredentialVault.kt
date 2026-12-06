package com.animecaos.mobile

import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyProperties
import android.util.AtomicFile
import java.io.File
import java.nio.ByteBuffer
import java.nio.charset.StandardCharsets
import java.security.KeyStore
import java.security.MessageDigest
import javax.crypto.Cipher
import javax.crypto.KeyGenerator
import javax.crypto.SecretKey
import javax.crypto.spec.GCMParameterSpec

class CredentialNotFoundException : Exception("Credential not found")

/** Stores credential bytes encrypted with an AES key protected by Android Keystore. */
class AndroidCredentialVault(context: android.content.Context) {
    private val directory = File(context.noBackupFilesDir, "animecaos/credentials")
    private val lock = Any()

    fun get(key: String): String = synchronized(lock) {
        val entry = entryFile(key)
        if (!entry.exists()) throw CredentialNotFoundException()
        val contents = AtomicFile(entry).openRead().use { it.readBytes() }
        decrypt(contents).toString(StandardCharsets.UTF_8)
    }

    fun set(key: String, value: String) = synchronized(lock) {
        if (value.toByteArray(StandardCharsets.UTF_8).size > MAX_VALUE_BYTES) {
            throw IllegalArgumentException("Credential value exceeds the allowed size")
        }
        if (!directory.exists() && !directory.mkdirs()) {
            throw IllegalStateException("Could not create private credential storage")
        }
        val encrypted = encrypt(value.toByteArray(StandardCharsets.UTF_8))
        val atomicFile = AtomicFile(entryFile(key))
        val output = atomicFile.startWrite()
        try {
            output.write(encrypted)
            atomicFile.finishWrite(output)
        } catch (failure: Throwable) {
            atomicFile.failWrite(output)
            throw failure
        }
    }

    fun delete(key: String) = synchronized(lock) {
        val entry = entryFile(key)
        if (!entry.exists()) throw CredentialNotFoundException()
        AtomicFile(entry).delete()
    }

    private fun entryFile(key: String): File {
        require(key.isNotEmpty() && key.length <= MAX_KEY_CHARS && key.none { it == '\u0000' || it == '\r' || it == '\n' }) {
            "Invalid credential key"
        }
        val digest = MessageDigest.getInstance("SHA-256").digest(key.toByteArray(StandardCharsets.UTF_8))
        return File(directory, digest.joinToString("") { "%02x".format(it) } + ".cred")
    }

    private fun encrypt(plaintext: ByteArray): ByteArray {
        val cipher = Cipher.getInstance(TRANSFORMATION)
        cipher.init(Cipher.ENCRYPT_MODE, getOrCreateKey())
        val iv = cipher.iv
        val ciphertext = cipher.doFinal(plaintext)
        return ByteBuffer.allocate(MAGIC.size + iv.size + ciphertext.size)
            .put(MAGIC)
            .put(iv)
            .put(ciphertext)
            .array()
    }

    private fun decrypt(contents: ByteArray): ByteArray {
        require(contents.size > MAGIC.size + IV_BYTES + GCM_TAG_BYTES) { "Invalid encrypted credential record" }
        require(contents.copyOfRange(0, MAGIC.size).contentEquals(MAGIC)) { "Unsupported credential record format" }
        val iv = contents.copyOfRange(MAGIC.size, MAGIC.size + IV_BYTES)
        val ciphertext = contents.copyOfRange(MAGIC.size + IV_BYTES, contents.size)
        val cipher = Cipher.getInstance(TRANSFORMATION)
        cipher.init(Cipher.DECRYPT_MODE, getOrCreateKey(), GCMParameterSpec(GCM_TAG_BYTES * 8, iv))
        return cipher.doFinal(ciphertext)
    }

    private fun getOrCreateKey(): SecretKey {
        val keyStore = KeyStore.getInstance(KEYSTORE_PROVIDER).apply { load(null) }
        (keyStore.getKey(KEY_ALIAS, null) as? SecretKey)?.let { return it }
        val generator = KeyGenerator.getInstance(KeyProperties.KEY_ALGORITHM_AES, KEYSTORE_PROVIDER)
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

    private companion object {
        const val KEY_ALIAS = "com.animecaos.mobile.credentials.v1"
        const val KEYSTORE_PROVIDER = "AndroidKeyStore"
        const val TRANSFORMATION = "AES/GCM/NoPadding"
        const val MAX_KEY_CHARS = 256
        const val MAX_VALUE_BYTES = 48 * 1024
        const val IV_BYTES = 12
        const val GCM_TAG_BYTES = 16
        val MAGIC = byteArrayOf('A'.code.toByte(), 'C'.code.toByte(), 'V'.code.toByte(), 1)
    }
}
