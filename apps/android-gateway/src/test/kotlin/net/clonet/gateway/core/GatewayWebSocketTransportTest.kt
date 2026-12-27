package net.clonet.gateway.core

import okhttp3.Response
import okhttp3.WebSocket
import okhttp3.WebSocketListener
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import java.net.URI
import java.util.concurrent.CountDownLatch
import java.util.concurrent.TimeUnit
import java.util.concurrent.atomic.AtomicReference
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFalse
import kotlin.test.assertTrue

class GatewayWebSocketTransportTest {
    @Test
    fun connectsWithBearerHeaderAndSendsInitialCapabilitySnapshot() {
        val server = MockWebServer()
        val authorization = AtomicReference<String?>()
        val firstMessage = AtomicReference<String?>()
        val received = CountDownLatch(1)
        val serverClosed = CountDownLatch(1)
        server.enqueue(
            MockResponse().withWebSocketUpgrade(
                object : WebSocketListener() {
                    override fun onOpen(webSocket: WebSocket, response: Response) {
                        authorization.set(response.request.header("Authorization"))
                    }

                    override fun onMessage(webSocket: WebSocket, text: String) {
                        firstMessage.set(text)
                        received.countDown()
                    }

                    override fun onClosing(webSocket: WebSocket, code: Int, reason: String) {
                        webSocket.close(code, reason)
                    }

                    override fun onClosed(webSocket: WebSocket, code: Int, reason: String) {
                        serverClosed.countDown()
                    }
                },
            ),
        )
        server.start()

        val connected = CountDownLatch(1)
        val transport = GatewayWebSocketTransport(
            config = GatewayConnectionConfig(
                endpoint = URI(server.url("/v1/device/ws").toString().replaceFirst("http", "ws")),
                deviceCredential = "test-device-credential",
            ),
            listener = testListener(onConnect = { connected.countDown() }),
        )

        try {
            assertTrue(transport.connect(Capabilities(sms = true, voice = false, data = true)))
            assertTrue(connected.await(3, TimeUnit.SECONDS))
            assertTrue(received.await(3, TimeUnit.SECONDS))
            assertEquals("Bearer test-device-credential", authorization.get())
            assertEquals(
                """{"type":"capabilities","capabilities":{"sms":true,"voice":false,"data":true}}""",
                firstMessage.get(),
            )
            assertFalse(transport.connect(Capabilities()))
        } finally {
            transport.close()
            assertTrue(serverClosed.await(3, TimeUnit.SECONDS), "WebSocket close handshake did not finish")
            server.shutdown()
        }
    }

    @Test
    fun sendsHeartbeatOnlyAfterConnectionIsOpen() {
        val server = MockWebServer()
        val messages = mutableListOf<String>()
        val received = CountDownLatch(2)
        val serverClosed = CountDownLatch(1)
        server.enqueue(
            MockResponse().withWebSocketUpgrade(
                object : WebSocketListener() {
                    override fun onMessage(webSocket: WebSocket, text: String) {
                        synchronized(messages) { messages.add(text) }
                        received.countDown()
                    }

                    override fun onClosing(webSocket: WebSocket, code: Int, reason: String) {
                        webSocket.close(code, reason)
                    }

                    override fun onClosed(webSocket: WebSocket, code: Int, reason: String) {
                        serverClosed.countDown()
                    }
                },
            ),
        )
        server.start()

        val connected = CountDownLatch(1)
        val transport = GatewayWebSocketTransport(
            config = GatewayConnectionConfig(
                endpoint = URI(server.url("/v1/device/ws").toString().replaceFirst("http", "ws")),
                deviceCredential = "test-device-credential",
            ),
            listener = testListener(onConnect = { connected.countDown() }),
        )

        try {
            assertFalse(transport.sendHeartbeat())
            assertTrue(transport.connect(Capabilities()))
            assertTrue(connected.await(3, TimeUnit.SECONDS))
            assertTrue(transport.sendHeartbeat())
            assertTrue(received.await(3, TimeUnit.SECONDS))
            synchronized(messages) {
                assertEquals("""{"type":"capabilities","capabilities":{"sms":false,"voice":false,"data":false}}""", messages[0])
                assertEquals("""{"type":"heartbeat"}""", messages[1])
            }
        } finally {
            transport.close()
            assertTrue(serverClosed.await(3, TimeUnit.SECONDS), "WebSocket close handshake did not finish")
            server.shutdown()
        }
    }

    private fun testListener(onConnect: () -> Unit = {}): GatewayWebSocketTransport.Listener =
        object : GatewayWebSocketTransport.Listener {
            override fun onConnected() = onConnect()
            override fun onServerMessage(message: GatewayServerMessage) = Unit
            override fun onDisconnected(code: Int, reason: String) = Unit
            override fun onFailure(cause: Throwable) {
                throw AssertionError("Unexpected WebSocket failure", cause)
            }
        }
}
