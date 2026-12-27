package net.clonet.gateway

import android.Manifest
import android.app.Activity
import android.content.pm.PackageManager
import android.os.Build
import android.os.Bundle
import android.text.InputType
import android.view.View
import android.view.ViewGroup
import android.view.WindowManager
import android.widget.Button
import android.widget.EditText
import android.widget.LinearLayout
import android.widget.TextView
import net.clonet.gateway.core.GatewayEnrollmentConfig
import java.net.URI

class GatewaySetupActivity : Activity() {
    private lateinit var screen: LinearLayout
    private lateinit var apiUrlInput: EditText
    private lateinit var enrollmentTokenInput: EditText
    private lateinit var deviceNameInput: EditText
    private lateinit var enrollButton: Button
    private lateinit var startSavedButton: Button
    private lateinit var statusText: TextView
    private var pendingEnrollment: PendingEnrollment? = null
    private var pendingStartSaved = false
    private var enrollmentCall: okhttp3.Call? = null

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        window.setFlags(WindowManager.LayoutParams.FLAG_SECURE, WindowManager.LayoutParams.FLAG_SECURE)
        buildScreen()
    }

    private fun buildScreen() {
        screen = LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            setPadding(dp(24), dp(28), dp(24), dp(24))
            layoutParams = ViewGroup.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT)
        }
        screen.addView(TextView(this).apply { text = "CLONET Gateway"; textSize = 26f })
        screen.addView(TextView(this).apply {
            text = "Connect this device using a one-time enrollment token created by the CLONET account owner."
            textSize = 14f
            setPadding(0, dp(8), 0, dp(20))
        })

        apiUrlInput = field(
            "API address",
            "https://api.clonet.net",
            InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_VARIATION_URI,
        )
        enrollmentTokenInput = field(
            "One-time enrollment token",
            "Paste the token from your CLONET account",
            InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_VARIATION_PASSWORD,
        ).apply {
            isSaveEnabled = false
            importantForAutofill = View.IMPORTANT_FOR_AUTOFILL_NO
        }
        deviceNameInput = field(
            "Gateway name",
            "e.g. Home Gateway",
            InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_VARIATION_NORMAL,
        ).apply { setText(Build.MODEL.take(80)) }

        enrollButton = Button(this).apply {
            text = "Enroll and connect"
            setOnClickListener { requestNotificationPermissionOrEnroll() }
        }
        screen.addView(enrollButton)
        startSavedButton = Button(this).apply {
            text = "Start saved Gateway"
            visibility = if (GatewayServiceController.hasStoredGateway(this@GatewaySetupActivity)) View.VISIBLE else View.GONE
            setOnClickListener { requestNotificationPermissionOrStartSaved() }
        }
        screen.addView(startSavedButton)
        statusText = TextView(this).apply {
            text = "The enrollment token is single-use and expires. Keep it private."
            textSize = 13f
            setPadding(0, dp(16), 0, 0)
        }
        screen.addView(statusText)
        setContentView(screen)
    }

    private fun field(label: String, hint: String, type: Int): EditText {
        screen.addView(TextView(this).apply {
            text = label
            textSize = 14f
        })
        return EditText(this).apply {
            this.hint = hint
            inputType = type
            setSingleLine(true)
            screen.addView(this)
        }
    }

    private fun requestNotificationPermissionOrEnroll() {
        pendingStartSaved = false
        if (Build.VERSION.SDK_INT >= 33 &&
            checkSelfPermission(Manifest.permission.POST_NOTIFICATIONS) != PackageManager.PERMISSION_GRANTED
        ) {
            pendingEnrollment = readPendingEnrollment()
            if (pendingEnrollment == null) return
            requestPermissions(arrayOf(Manifest.permission.POST_NOTIFICATIONS), NOTIFICATION_PERMISSION_REQUEST)
            statusText.text = "Allow notifications so the persistent gateway connection status remains visible."
            return
        }
        beginEnrollment()
    }

    private fun requestNotificationPermissionOrStartSaved() {
        pendingStartSaved = true
        if (Build.VERSION.SDK_INT >= 33 &&
            checkSelfPermission(Manifest.permission.POST_NOTIFICATIONS) != PackageManager.PERMISSION_GRANTED
        ) {
            requestPermissions(arrayOf(Manifest.permission.POST_NOTIFICATIONS), NOTIFICATION_PERMISSION_REQUEST)
            statusText.text = "Allow notifications so the persistent gateway connection status remains visible."
            return
        }
        startSavedGateway()
    }

    private fun startSavedGateway() {
        pendingStartSaved = false
        try {
            GatewayServiceController.start(this)
            statusText.text = "Saved Gateway connection is starting."
        } catch (_: Exception) {
            statusText.text = "Could not start the saved Gateway. Check Android foreground-service permissions."
        }
    }

    override fun onRequestPermissionsResult(
        requestCode: Int,
        permissions: Array<out String>,
        grantResults: IntArray,
    ) {
        super.onRequestPermissionsResult(requestCode, permissions, grantResults)
        if (requestCode != NOTIFICATION_PERMISSION_REQUEST) return
        if (grantResults.firstOrNull() == PackageManager.PERMISSION_GRANTED) {
            if (pendingStartSaved) startSavedGateway() else beginEnrollment()
        } else {
            pendingEnrollment = null
            pendingStartSaved = false
            statusText.text = "Notification permission is required before starting the persistent gateway service."
        }
    }

    private fun readPendingEnrollment(): PendingEnrollment? {
        val api = apiUrlInput.text.toString().trim()
        val token = enrollmentTokenInput.text.toString().trim()
        val name = deviceNameInput.text.toString().trim()
        if (token.isEmpty() || name.isEmpty()) {
            statusText.text = "Enter the one-time enrollment token and a gateway name."
            return null
        }
        return try {
            PendingEnrollment(GatewayEnrollmentConfig(URI(api)), token, name)
        } catch (failure: Exception) {
            statusText.text = failure.message ?: "Enter a valid HTTPS API address."
            null
        }
    }

    private fun beginEnrollment() {
        val input = pendingEnrollment ?: readPendingEnrollment() ?: return
        pendingEnrollment = null
        enrollButton.isEnabled = false
        enrollButton.text = "Enrolling…"
        statusText.text = "Consuming the one-time enrollment token securely."

        enrollmentCall = GatewayEnrollmentClient.enroll(input.config, input.token, input.name) { result ->
            runOnUiThread {
                enrollmentCall = null
                result.fold(
                    onSuccess = { enrolled ->
                        try {
                            GatewayServiceController.provisionAndStart(this, input.config.websocketEndpoint, enrolled.credential)
                            enrollmentTokenInput.text.clear()
                            statusText.text = "Gateway enrolled. Secure connection is starting."
                            startSavedButton.visibility = View.VISIBLE
                        } catch (_: Exception) {
                            statusText.text = "Enrollment succeeded, but the gateway service could not start. Reopen setup and retry."
                        }
                    },
                    onFailure = { statusText.text = it.message ?: "Enrollment failed. Check the API address and token." },
                )
                enrollButton.isEnabled = true
                enrollButton.text = "Enroll and connect"
            }
        }
    }

    override fun onDestroy() {
        enrollmentCall?.cancel()
        enrollmentCall = null
        super.onDestroy()
    }

    private fun dp(value: Int): Int = (value * resources.displayMetrics.density).toInt()

    private data class PendingEnrollment(
        val config: GatewayEnrollmentConfig,
        val token: String,
        val name: String,
    )

    companion object {
        private const val NOTIFICATION_PERMISSION_REQUEST = 7301
    }
}
