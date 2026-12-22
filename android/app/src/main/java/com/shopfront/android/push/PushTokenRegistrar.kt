package com.shopfront.android.push

import com.shopfront.android.data.repository.AccountRepository

/** Sends the device's push token to the backend after sign-in. */
class PushTokenRegistrar(private val accounts: AccountRepository) {
    suspend fun register() {
        val token = currentToken() ?: return
        runCatching { accounts.registerDevice(token) }
    }

    // The messaging SDK is out of scope for the demo; a real app reads the token from it.
    private fun currentToken(): String? = System.getProperty("shopfront.pushToken")
}
