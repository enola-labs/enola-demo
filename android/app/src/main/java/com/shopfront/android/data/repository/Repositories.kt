package com.shopfront.android.data.repository

import com.shopfront.android.data.api.Account
import com.shopfront.android.data.api.AccountUpdate
import com.shopfront.android.data.api.AddItemRequest
import com.shopfront.android.data.api.Cart
import com.shopfront.android.data.api.DeviceRequest
import com.shopfront.android.data.api.LoginRequest
import com.shopfront.android.data.api.Order
import com.shopfront.android.data.api.Product
import com.shopfront.android.data.api.ShopfrontApi
import com.shopfront.android.data.api.TokenStore

class SessionRepository(private val api: ShopfrontApi, private val tokens: TokenStore) {
    val signedIn: Boolean get() = tokens.token != null

    suspend fun signIn(email: String) {
        tokens.token = api.login(LoginRequest(email)).token
    }
}

class CatalogRepository(private val api: ShopfrontApi) {
    suspend fun products(): List<Product> = api.products()
    suspend fun product(id: String): Product = api.product(id)
}

class CartRepository(private val api: ShopfrontApi) {
    suspend fun cart(): Cart = api.cart()
    suspend fun add(productId: String, quantity: Int = 1): Cart = api.addToCart(AddItemRequest(productId, quantity))
    suspend fun remove(itemId: String): Cart = api.removeFromCart(itemId)
}

class OrderRepository(private val api: ShopfrontApi) {
    suspend fun orders(): List<Order> = api.orders()
    suspend fun place(): Order = api.placeOrder()
    suspend fun order(id: String): Order = api.order(id)
}

class AccountRepository(private val api: ShopfrontApi) {
    suspend fun account(): Account = api.account()
    suspend fun update(name: String?, phone: String?): Account = api.updateAccount(AccountUpdate(name, phone))
    suspend fun registerDevice(token: String) = api.registerDevice(DeviceRequest(token))
}

class WishlistRepository(private val api: ShopfrontApi) {
    suspend fun wishlist(): List<Product> = api.wishlist()
}
