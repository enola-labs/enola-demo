package com.shopfront.android

import android.app.Application
import com.shopfront.android.data.api.ApiFactory
import com.shopfront.android.data.api.TokenStore
import com.shopfront.android.data.repository.AccountRepository
import com.shopfront.android.data.repository.CartRepository
import com.shopfront.android.data.repository.CatalogRepository
import com.shopfront.android.data.repository.OrderRepository
import com.shopfront.android.data.repository.SessionRepository

/** Builds the object graph once per process. */
class AppContainer {
    private val tokens = TokenStore()
    private val api = ApiFactory.create(tokens)

    val session = SessionRepository(api, tokens)
    val catalog = CatalogRepository(api)
    val cart = CartRepository(api)
    val orders = OrderRepository(api)
    val account = AccountRepository(api)
}

class ShopfrontApp : Application() {
    val container by lazy { AppContainer() }
}
