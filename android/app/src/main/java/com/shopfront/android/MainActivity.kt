package com.shopfront.android

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.NavigationBar
import androidx.compose.material3.NavigationBarItem
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.navigation.compose.NavHost
import androidx.navigation.compose.composable
import androidx.navigation.compose.rememberNavController
import com.shopfront.android.push.PushTokenRegistrar
import com.shopfront.android.ui.account.AccountScreen
import com.shopfront.android.ui.cart.CartScreen
import com.shopfront.android.ui.catalog.CatalogScreen
import com.shopfront.android.ui.catalog.ProductScreen
import com.shopfront.android.ui.login.LoginScreen
import com.shopfront.android.ui.orders.OrderScreen
import com.shopfront.android.ui.orders.OrdersScreen

class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        val container = (application as ShopfrontApp).container
        setContent { MaterialTheme { ShopfrontRoot(container) } }
    }
}

@Composable
fun ShopfrontRoot(container: AppContainer) {
    var signedIn by remember { mutableStateOf(container.session.signedIn) }
    if (!signedIn) {
        LoginScreen(container.session) { signedIn = true }
        return
    }
    LaunchedEffect(Unit) { PushTokenRegistrar(container.account).register() }
    val nav = rememberNavController()
    Scaffold(bottomBar = {
        NavigationBar {
            listOf("catalog" to "Shop", "cart" to "Cart", "orders" to "Orders", "account" to "Account").forEach { (route, label) ->
                NavigationBarItem(selected = false, onClick = { nav.navigate(route) }, icon = {}, label = { Text(label) })
            }
        }
    }) { padding ->
        NavHost(nav, startDestination = "catalog", modifier = Modifier.padding(padding)) {
            composable("catalog") { CatalogScreen(container.catalog, container.cart) { nav.navigate("product/$it") } }
            composable("product/{id}") { ProductScreen(container.catalog, container.cart, it.arguments?.getString("id").orEmpty()) }
            composable("cart") { CartScreen(container.cart, container.orders) { nav.navigate("order/$it") } }
            composable("orders") { OrdersScreen(container.orders) { nav.navigate("order/$it") } }
            composable("order/{id}") { OrderScreen(container.orders, it.arguments?.getString("id").orEmpty()) }
            composable("account") { AccountScreen(container.account) }
        }
    }
}
