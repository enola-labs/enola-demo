package com.shopfront.android.ui.cart

import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material3.Button
import androidx.compose.material3.ListItem
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import com.shopfront.android.data.api.Cart
import com.shopfront.android.data.repository.CartRepository
import com.shopfront.android.data.repository.OrderRepository
import kotlinx.coroutines.launch

@Composable
fun CartScreen(cart: CartRepository, orders: OrderRepository, onPlaced: (String) -> Unit) {
    var current by remember { mutableStateOf<Cart?>(null) }
    val scope = rememberCoroutineScope()
    LaunchedEffect(Unit) { current = cart.cart() }
    LazyColumn {
        items(current?.items.orEmpty()) { item ->
            ListItem(
                headlineContent = { Text("${item.productId} x ${item.quantity}") },
                trailingContent = { Button(onClick = { scope.launch { current = cart.remove(item.id) } }) { Text("Remove") } },
            )
        }
        item {
            Button(
                enabled = !current?.items.isNullOrEmpty(),
                onClick = { scope.launch { onPlaced(orders.place().id) } },
            ) { Text("Place order") }
        }
    }
}
