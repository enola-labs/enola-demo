package com.shopfront.android.ui.catalog

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Column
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
import androidx.compose.ui.Modifier
import com.shopfront.android.data.api.Product
import com.shopfront.android.data.repository.CartRepository
import com.shopfront.android.data.repository.CatalogRepository
import com.shopfront.android.ui.formatPrice
import kotlinx.coroutines.launch

@Composable
fun CatalogScreen(catalog: CatalogRepository, cart: CartRepository, onOpen: (String) -> Unit) {
    var products by remember { mutableStateOf(emptyList<Product>()) }
    val scope = rememberCoroutineScope()
    LaunchedEffect(Unit) { products = catalog.products() }
    LazyColumn {
        items(products) { p ->
            ListItem(
                modifier = Modifier.clickable { onOpen(p.id) },
                headlineContent = { Text(p.name) },
                supportingContent = { Text(formatPrice(p.priceCents)) },
                trailingContent = { Button(onClick = { scope.launch { cart.add(p.id) } }) { Text("Add") } },
            )
        }
    }
}

@Composable
fun ProductScreen(catalog: CatalogRepository, cart: CartRepository, id: String) {
    var product by remember { mutableStateOf<Product?>(null) }
    val scope = rememberCoroutineScope()
    LaunchedEffect(id) { product = catalog.product(id) }
    product?.let { p ->
        Column {
            Text(p.name)
            Text(p.description)
            Text(formatPrice(p.priceCents))
            Button(onClick = { scope.launch { cart.add(p.id) } }) { Text("Add to cart") }
        }
    }
}
