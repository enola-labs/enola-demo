package com.shopfront.android.data.api

import com.shopfront.android.BuildConfig
import okhttp3.OkHttpClient
import retrofit2.Retrofit
import retrofit2.converter.gson.GsonConverterFactory

/** Holds the session token every request carries. */
class TokenStore {
    @Volatile var token: String? = null
}

object ApiFactory {
    fun create(tokens: TokenStore, baseUrl: String = BuildConfig.API_BASE_URL): ShopfrontApi {
        val client = OkHttpClient.Builder()
            .addInterceptor { chain ->
                val request = tokens.token?.let {
                    chain.request().newBuilder().header("Authorization", "Bearer $it").build()
                } ?: chain.request()
                chain.proceed(request)
            }
            .build()
        return Retrofit.Builder()
            .baseUrl(baseUrl)
            .client(client)
            .addConverterFactory(GsonConverterFactory.create())
            .build()
            .create(ShopfrontApi::class.java)
    }
}
