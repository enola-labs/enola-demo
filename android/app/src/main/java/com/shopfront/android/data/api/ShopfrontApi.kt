package com.shopfront.android.data.api

import retrofit2.http.Body
import retrofit2.http.DELETE
import retrofit2.http.GET
import retrofit2.http.POST
import retrofit2.http.PUT
import retrofit2.http.Path

/** The Shopfront API. Paths are relative to the versioned base URL in [ApiFactory]. */
interface ShopfrontApi {
    @POST("auth/login")
    suspend fun login(@Body body: LoginRequest): Session

    @GET("products")
    suspend fun products(): List<Product>

    @GET("products/{id}")
    suspend fun product(@Path("id") id: String): Product

    @GET("cart")
    suspend fun cart(): Cart

    @POST("cart/items")
    suspend fun addToCart(@Body body: AddItemRequest): Cart

    @DELETE("cart/items/{itemId}")
    suspend fun removeFromCart(@Path("itemId") itemId: String): Cart

    @GET("orders")
    suspend fun orders(): List<Order>

    @POST("orders")
    suspend fun placeOrder(): Order

    @GET("orders/{id}")
    suspend fun order(@Path("id") id: String): Order

    @GET("account")
    suspend fun account(): Account

    @PUT("account")
    suspend fun updateAccount(@Body body: AccountUpdate): Account

    @GET("wishlist")
    suspend fun wishlist(): List<Product>

    @POST("devices")
    suspend fun registerDevice(@Body body: DeviceRequest)
}
