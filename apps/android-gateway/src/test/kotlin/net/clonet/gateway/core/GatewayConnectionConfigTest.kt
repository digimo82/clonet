package net.clonet.gateway.core

import java.net.URI
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFailsWith

class GatewayConnectionConfigTest {
    @Test
    fun acceptsSecureEndpointAndKeepsCredentialInHeader() {
        val config = GatewayConnectionConfig(
            URI("wss://api.clonet.net/v1/device/ws"),
            "device-secret",
        )
        assertEquals("Bearer device-secret", config.authorizationHeader)
    }

    @Test
    fun allowsInsecureWebsocketOnlyOnLocalhost() {
        GatewayConnectionConfig(URI("ws://localhost:8080/v1/device/ws"), "secret")
        assertFailsWith<IllegalArgumentException> {
            GatewayConnectionConfig(URI("ws://api.clonet.net/v1/device/ws"), "secret")
        }
    }

    @Test
    fun rejectsCredentialBearingOrQueryBasedEndpointUrls() {
        assertFailsWith<IllegalArgumentException> {
            GatewayConnectionConfig(URI("wss://secret@api.clonet.net/v1/device/ws"), "secret")
        }
        assertFailsWith<IllegalArgumentException> {
            GatewayConnectionConfig(URI("wss://api.clonet.net/v1/device/ws?token=secret"), "secret")
        }
    }
}
