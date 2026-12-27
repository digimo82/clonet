package net.clonet.gateway.core

import java.net.URI

data class GatewayConnectionConfig(
    val endpoint: URI,
    val deviceCredential: String,
) {
    init {
        require(endpoint.host != null) { "Gateway endpoint must include a host" }
        require(endpoint.rawUserInfo == null) { "Credentials must not be embedded in the endpoint URL" }
        require(endpoint.rawQuery == null && endpoint.rawFragment == null) {
            "Gateway endpoint must not contain query parameters or fragments"
        }
        val secure = endpoint.scheme.equals("wss", ignoreCase = true)
        val localDevelopment = endpoint.scheme.equals("ws", ignoreCase = true) &&
            (endpoint.host.equals("localhost", ignoreCase = true) ||
                endpoint.host == "127.0.0.1" || endpoint.host == "::1")
        require(secure || localDevelopment) {
            "WSS is required except for an explicit localhost development endpoint"
        }
        require(deviceCredential.isNotBlank()) { "Device credential is required" }
        require(!deviceCredential.any(Char::isWhitespace)) { "Device credential must not contain whitespace" }
    }

    val authorizationHeader: String
        get() = "Bearer $deviceCredential"
}
