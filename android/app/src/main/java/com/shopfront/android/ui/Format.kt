package com.shopfront.android.ui

import java.text.NumberFormat
import java.util.Currency
import java.util.Locale

fun formatPrice(cents: Long): String =
    NumberFormat.getCurrencyInstance(Locale.GERMANY).apply { currency = Currency.getInstance("EUR") }.format(cents / 100.0)
