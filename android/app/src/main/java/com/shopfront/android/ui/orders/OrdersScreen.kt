package com.shopfront.android.ui.orders

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material3.ListItem
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import com.shopfront.android.data.api.Order
import com.shopfront.android.data.repository.OrderRepository
import com.shopfront.android.ui.formatPrice

@Composable
fun OrdersScreen(orders: OrderRepository, onOpen: (String) -> Unit) {
    var list by remember { mutableStateOf(emptyList<Order>()) }
    LaunchedEffect(Unit) { list = orders.orders() }
    LazyColumn {
        items(list) { o ->
            ListItem(
                modifier = Modifier.clickable { onOpen(o.id) },
                headlineContent = { Text(o.id) },
                supportingContent = { Text("${o.status}, ${formatPrice(o.totalCents)}") },
            )
        }
    }
}

@Composable
fun OrderScreen(orders: OrderRepository, id: String) {
    var order by remember { mutableStateOf<Order?>(null) }
    LaunchedEffect(id) { order = orders.order(id) }
    order?.let { o ->
        Column {
            Text("Order ${o.id}")
            Text("${o.status}, ${formatPrice(o.totalCents)}")
        }
    }
}
