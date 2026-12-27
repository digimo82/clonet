package net.clonet.gateway.core

import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.Response
import okhttp3.WebSocket
import okhttp3.WebSocketListener
import java.util.concurrent.TimeUnit

/**
 * Native WebSocket transport for Gateway Protocol v1.
 *
 * OkHttp automatically answers server ping control frames. The server's pong
 * handler renews the presence lease; this client also sends an initial
 * capability snapshot and exposes explicit heartbeat/report methods.
 *
 * This class owns one connection only. Lifecycle and reconnect orchestration
 * belong to the Android service/agent layer, not this transport adapter.
 */
class GatewayWebSocketTransport(
    private val config: GatewayConnectionConfig,
    private val listener: Listener,
    private val protocol: GatewayProtocol = GatewayProtocol(),
    private val client: OkHttpClient = defaultClient(),
) : AutoCloseable {
    interface Listener {
        fun onConnected()
        fun onServerMessage(message: GatewayServerMessage)
        fun onDisconnected(code: Int, reason: String)
        fun onFailure(cause: Throwable)
    }

    @Volatile
    private var webSocket: WebSocket? = null

    @Synchronized
    fun connect(capabilities: Capabilities): Boolean {
        if (webSocket != null) return false

        val request = Request.Builder()
            .url(config.endpoint.toString())
            .header("Authorization", config.authorizationHeader)
            .build()

        webSocket = client.newWebSocket(
            request,
            object : WebSocketListener() {
                override fun onOpen(webSocket: WebSocket, response: Response) {
                    this@GatewayWebSocketTransport.webSocket = webSocket
                    if (!sendCapabilities(capabilities)) {
                        webSocket.close(1011, "initial capability report could not be queued")
                        return
                    }
                    listener.onConnected()
                }

                override fun onMessage(webSocket: WebSocket, text: String) {
                    try {
                        listener.onServerMessage(protocol.decodeServerMessage(text))
                    } catch (failure: Exception) {
                        webSocket.close(1008, "invalid server message")
                        listener.onFailure(failure)
                    }
                }

                override fun onClosing(webSocket: WebSocket, code: Int, reason: String) {
                    webSocket.close(code, reason)
                }

                override fun onClosed(webSocket: WebSocket, code: Int, reason: String) {
                    this@GatewayWebSocketTransport.webSocket = null
                    listener.onDisconnected(code, reason)
                }

                override fun onFailure(webSocket: WebSocket, t: Throwable, response: Response?) {
                    this@GatewayWebSocketTransport.webSocket = null
                    listener.onFailure(t)
                }
            },
        )
        return true
    }

    fun sendHeartbeat(): Boolean =
        send(GatewayClientMessage.Heartbeat)

    fun sendCapabilities(capabilities: Capabilities): Boolean =
        send(GatewayClientMessage.CapabilityReport(capabilities))

    private fun send(message: GatewayClientMessage): Boolean {
        val current = webSocket ?: return false
        return current.send(protocol.encode(message))
    }

    @Synchronized
    override fun close() {
        webSocket?.close(1000, "gateway service stopped")
        webSocket = null
    }

    companion object {
        private fun defaultClient(): OkHttpClient =
            OkHttpClient.Builder()
                .pingInterval(25, TimeUnit.SECONDS)
                .build()
    }
}
