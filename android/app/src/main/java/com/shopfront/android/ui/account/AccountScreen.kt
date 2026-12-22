package com.shopfront.android.ui.account

import androidx.compose.foundation.layout.Column
import androidx.compose.material3.Button
import androidx.compose.material3.Text
import androidx.compose.material3.TextField
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import com.shopfront.android.data.api.Account
import com.shopfront.android.data.repository.AccountRepository
import kotlinx.coroutines.launch

@Composable
fun AccountScreen(accounts: AccountRepository) {
    var account by remember { mutableStateOf<Account?>(null) }
    var phone by remember { mutableStateOf("") }
    val scope = rememberCoroutineScope()
    LaunchedEffect(Unit) { account = accounts.account() }
    account?.let { a ->
        Column {
            Text(a.name)
            Text(a.email)
            TextField(value = phone, onValueChange = { phone = it }, label = { Text(a.phone) })
            Button(onClick = { scope.launch { account = accounts.update(name = null, phone = phone) } }) { Text("Save") }
        }
    }
}
