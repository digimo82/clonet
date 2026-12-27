package net.clonet.gateway

import android.content.Context
import android.content.Intent
import net.clonet.gateway.core.GatewayConnectionConfig
import java.net.URI

/** Provisioning boundary for enrollment. Device credentials are never placed in Intents. */
object GatewayServiceController {
    private const val PREFERENCES_NAME = "clonet_gateway_service"
    private const val ENDPOINT_KEY = "gateway_endpoint"

    fun provisionAndStart(context: Context, endpoint: URI, deviceCredential: String) {
        GatewayConnectionConfig(endpoint, deviceCredential)
        val appContext = context.applicationContext
        check(
            appContext.getSharedPreferences(PREFERENCES_NAME, Context.MODE_PRIVATE)
                .edit().putString(ENDPOINT_KEY, endpoint.toASCIIString()).commit(),
        ) { "Unable to save gateway endpoint" }
        GatewayCredentialStore(appContext).store(deviceCredential)
        start(appContext)
    }

    fun start(context: Context) {
        val appContext = context.applicationContext
        appContext.startForegroundService(
            Intent(appContext, GatewayForegroundService::class.java).setAction(GatewayForegroundService.ACTION_START),
        )
    }

    fun hasStoredGateway(context: Context): Boolean {
        val appContext = context.applicationContext
        val endpoint = endpoint(appContext) ?: return false
        return try {
            val credential = GatewayCredentialStore(appContext).read() ?: return false
            GatewayConnectionConfig(endpoint, credential)
            true
        } catch (_: Exception) {
            false
        }
    }

    fun stop(context: Context) {
        val appContext = context.applicationContext
        appContext.stopService(Intent(appContext, GatewayForegroundService::class.java))
    }

    internal fun endpoint(context: Context): URI? {
        val value = context.getSharedPreferences(PREFERENCES_NAME, Context.MODE_PRIVATE)
            .getString(ENDPOINT_KEY, null) ?: return null
        return runCatching { URI(value) }.getOrNull()
    }
}
