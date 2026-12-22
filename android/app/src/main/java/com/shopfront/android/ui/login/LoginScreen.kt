package com.shopfront.android.ui.login

import androidx.compose.foundation.layout.Column
import androidx.compose.material3.Button
import androidx.compose.material3.Text
import androidx.compose.material3.TextField
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import com.shopfront.android.data.repository.SessionRepository
import kotlinx.coroutines.launch

@Composable
fun LoginScreen(session: SessionRepository, onSignedIn: () -> Unit) {
    var email by remember { mutableStateOf("ada@example.com") }
    val scope = rememberCoroutineScope()
    Column {
        TextField(value = email, onValueChange = { email = it })
        Button(onClick = { scope.launch { session.signIn(email); onSignedIn() } }) { Text("Sign in") }
    }
}
