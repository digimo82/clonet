package net.clonet.gateway.core

import java.net.URI

/** Converts an owner-issued HTTPS enrollment API origin into consume and WSS endpoints. */
data class GatewayEnrollmentConfig(val apiBase: URI) {
    init {
        require(apiBase.host != null) { "API base URL must include a host" }
        require(apiBase.scheme.equals("https", ignoreCase = true)) { "HTTPS is required for gateway enrollment" }
        require(apiBase.rawUserInfo == null) { "API base URL must not contain credentials" }
        require(apiBase.rawQuery == null && apiBase.rawFragment == null) {
            "API base URL must not contain query parameters or fragments"
        }
        require(apiBase.path.isNullOrEmpty() || apiBase.path == "/") {
            "API base URL must point to the API origin, not a nested path"
        }
    }

    val consumeEndpoint: URI
        get() = URI("https", null, apiBase.host, apiBase.port, "/v1/device-enrollments/consume", null, null)

    val websocketEndpoint: URI
        get() = URI("wss", null, apiBase.host, apiBase.port, "/v1/device/ws", null, null)
}
