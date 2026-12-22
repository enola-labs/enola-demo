package com.shopfront.android.data.api

data class Product(
    val id: String,
    val name: String,
    val description: String,
    val priceCents: Long,
    val stock: Int,
)

data class CartItem(val id: String, val productId: String, val quantity: Int)

data class Cart(val userId: String, val items: List<CartItem>?)

data class Order(
    val id: String,
    val items: List<CartItem>,
    val totalCents: Long,
    val status: String,
    val placedAt: String,
)

data class Account(val userId: String, val email: String, val name: String, val phone: String)

data class Session(val token: String, val userId: String)

data class LoginRequest(val email: String)

data class AddItemRequest(val productId: String, val quantity: Int)

data class AccountUpdate(val name: String? = null, val phone: String? = null)

data class DeviceRequest(val token: String, val platform: String = "android")
