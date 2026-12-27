package net.clonet.gateway.core

import java.net.URI
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFailsWith

class GatewayEnrollmentConfigTest {
    @Test
    fun derivesHttpsEnrollmentAndWssGatewayEndpoints() {
        val config = GatewayEnrollmentConfig(URI("https://api.clonet.net"))
        assertEquals(URI("https://api.clonet.net/v1/device-enrollments/consume"), config.consumeEndpoint)
        assertEquals(URI("wss://api.clonet.net/v1/device/ws"), config.websocketEndpoint)
    }

    @Test
    fun preservesCustomHttpsPort() {
        val config = GatewayEnrollmentConfig(URI("https://api.clonet.net:8443/"))
        assertEquals(URI("https://api.clonet.net:8443/v1/device-enrollments/consume"), config.consumeEndpoint)
        assertEquals(URI("wss://api.clonet.net:8443/v1/device/ws"), config.websocketEndpoint)
    }

    @Test
    fun rejectsInsecureOrAmbiguousApiOrigins() {
        assertFailsWith<IllegalArgumentException> { GatewayEnrollmentConfig(URI("http://localhost:8080")) }
        assertFailsWith<IllegalArgumentException> { GatewayEnrollmentConfig(URI("http://api.clonet.net")) }
        assertFailsWith<IllegalArgumentException> { GatewayEnrollmentConfig(URI("https://api.clonet.net/custom")) }
        assertFailsWith<IllegalArgumentException> { GatewayEnrollmentConfig(URI("https://user:pass@api.clonet.net")) }
        assertFailsWith<IllegalArgumentException> { GatewayEnrollmentConfig(URI("https://api.clonet.net?token=secret")) }
    }
}
