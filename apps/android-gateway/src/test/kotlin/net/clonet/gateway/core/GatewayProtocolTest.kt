package net.clonet.gateway.core

import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFailsWith

class GatewayProtocolTest {
    private val protocol = GatewayProtocol()

    @Test
    fun encodesHeartbeatUsingV1Discriminator() {
        assertEquals("""{"type":"heartbeat"}""", protocol.encode(GatewayClientMessage.Heartbeat))
    }

    @Test
    fun encodesCompleteCapabilityAvailabilityReport() {
        assertEquals(
            """{"type":"capabilities","capabilities":{"sms":true,"voice":false,"data":true}}""",
            protocol.encode(
                GatewayClientMessage.CapabilityReport(
                    Capabilities(sms = true, voice = false, data = true),
                ),
            ),
        )
    }

    @Test
    fun decodesAcknowledgement() {
        assertEquals(
            GatewayServerMessage.Ack("heartbeat", "2026-12-27T00:00:00Z"),
            protocol.decodeServerMessage(
                """{"type":"ack","request_type":"heartbeat","server_time":"2026-12-27T00:00:00Z"}""",
            ),
        )
    }

    @Test
    fun decodesProtocolError() {
        assertEquals(
            GatewayServerMessage.Error("unsupported message type"),
            protocol.decodeServerMessage("""{"type":"error","message":"unsupported message type"}"""),
        )
    }

    @Test
    fun rejectsUnknownServerFieldsAndMessageTypes() {
        assertFailsWith<Exception> {
            protocol.decodeServerMessage("""{"type":"ack","request_type":"heartbeat","server_time":"now","extra":true}""")
        }
        assertFailsWith<Exception> {
            protocol.decodeServerMessage("""{"type":"unknown"}""")
        }
    }
}
