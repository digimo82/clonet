package net.clonet.gateway.core

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.encodeToString
import kotlinx.serialization.decodeFromString
import kotlinx.serialization.json.Json

@Serializable
data class Capabilities(
    val sms: Boolean = false,
    val voice: Boolean = false,
    val data: Boolean = false,
)

@Serializable
sealed interface GatewayClientMessage {
    @Serializable
    @SerialName("heartbeat")
    data object Heartbeat : GatewayClientMessage

    @Serializable
    @SerialName("capabilities")
    data class CapabilityReport(val capabilities: Capabilities) : GatewayClientMessage
}

@Serializable
sealed interface GatewayServerMessage {
    @Serializable
    @SerialName("ack")
    data class Ack(
        @SerialName("request_type") val requestType: String,
        @SerialName("server_time") val serverTime: String,
    ) : GatewayServerMessage

    @Serializable
    @SerialName("error")
    data class Error(val message: String) : GatewayServerMessage
}

class GatewayProtocol {
    private val json = Json {
        classDiscriminator = "type"
        ignoreUnknownKeys = false
        explicitNulls = false
        encodeDefaults = true
    }

    fun encode(message: GatewayClientMessage): String =
        json.encodeToString<GatewayClientMessage>(message)

    fun decodeServerMessage(payload: String): GatewayServerMessage =
        json.decodeFromString<GatewayServerMessage>(payload)
}
