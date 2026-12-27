package net.clonet.gateway.core

import java.util.concurrent.Executors
import java.util.concurrent.ScheduledFuture
import java.util.concurrent.TimeUnit

enum class GatewayConnectionState { STOPPED, CONNECTING, CONNECTED, WAITING_TO_RECONNECT }

interface GatewayReconnectScheduler : AutoCloseable {
    fun schedule(delayMillis: Long, task: () -> Unit): Cancellation
    fun interface Cancellation { fun cancel() }
    override fun close() = Unit
}

class ExecutorGatewayReconnectScheduler : GatewayReconnectScheduler {
    private val executor = Executors.newSingleThreadScheduledExecutor { task ->
        Thread(task, "clonet-gateway-reconnect").apply { isDaemon = true }
    }

    override fun schedule(delayMillis: Long, task: () -> Unit): GatewayReconnectScheduler.Cancellation {
        val future: ScheduledFuture<*> = executor.schedule(task, delayMillis, TimeUnit.MILLISECONDS)
        return GatewayReconnectScheduler.Cancellation { future.cancel(false) }
    }

    override fun close() { executor.shutdownNow() }
}

interface GatewayManagedTransport : AutoCloseable {
    interface Listener {
        fun onConnected()
        fun onServerMessage(message: GatewayServerMessage)
        fun onDisconnected(code: Int, reason: String)
        fun onFailure(cause: Throwable)
    }
    fun connect(capabilities: Capabilities): Boolean
    fun sendHeartbeat(): Boolean
    fun sendCapabilities(capabilities: Capabilities): Boolean
}

/** Owns reconnect policy and one active transport; Android lifecycle calls start() and close(). */
class GatewayReconnectSupervisor(
    private val transportFactory: (GatewayManagedTransport.Listener) -> GatewayManagedTransport,
    private val capabilities: () -> Capabilities,
    private val listener: Listener,
    private val reconnectPolicy: ReconnectPolicy = ReconnectPolicy(),
    private val scheduler: GatewayReconnectScheduler = ExecutorGatewayReconnectScheduler(),
    private val randomUnit: () -> Double = { Math.random() },
) : AutoCloseable {
    interface Listener {
        fun onStateChanged(state: GatewayConnectionState)
        fun onServerMessage(message: GatewayServerMessage)
        fun onFailure(cause: Throwable)
    }

    private var state = GatewayConnectionState.STOPPED
    private var transport: GatewayManagedTransport? = null
    private var pendingReconnect: GatewayReconnectScheduler.Cancellation? = null
    private var generation = 0L
    private var attempts = 0
    private var closed = false

    @Synchronized fun state(): GatewayConnectionState = state

    @Synchronized fun start() {
        check(!closed) { "Supervisor is closed" }
        if (state == GatewayConnectionState.STOPPED) connectNow()
    }

    @Synchronized fun sendHeartbeat(): Boolean =
        state == GatewayConnectionState.CONNECTED && transport?.sendHeartbeat() == true

    @Synchronized fun updateCapabilities(value: Capabilities): Boolean =
        state == GatewayConnectionState.CONNECTED && transport?.sendCapabilities(value) == true

    @Synchronized
    private fun connectNow() {
        if (closed) return
        pendingReconnect?.cancel()
        pendingReconnect = null
        val callbackGeneration = ++generation
        setState(GatewayConnectionState.CONNECTING)

        val managed = try {
            transportFactory(object : GatewayManagedTransport.Listener {
                override fun onConnected() = connected(callbackGeneration)
                override fun onServerMessage(message: GatewayServerMessage) =
                    serverMessage(callbackGeneration, message)
                override fun onDisconnected(code: Int, reason: String) =
                    disconnected(callbackGeneration, code, reason)
                override fun onFailure(cause: Throwable) = failed(callbackGeneration, cause)
            })
        } catch (failure: Throwable) {
            failed(callbackGeneration, failure)
            return
        }

        transport = managed
        val accepted = try {
            managed.connect(capabilities())
        } catch (failure: Throwable) {
            failed(callbackGeneration, failure)
            false
        }
        if (!accepted) failed(callbackGeneration, IllegalStateException("Transport rejected connection attempt"))
    }

    @Synchronized
    private fun connected(callbackGeneration: Long) {
        if (closed || callbackGeneration != generation || state != GatewayConnectionState.CONNECTING) return
        attempts = 0
        setState(GatewayConnectionState.CONNECTED)
    }

    @Synchronized
    private fun serverMessage(callbackGeneration: Long, message: GatewayServerMessage) {
        if (!closed && callbackGeneration == generation && state == GatewayConnectionState.CONNECTED) {
            listener.onServerMessage(message)
        }
    }

    @Synchronized
    private fun disconnected(callbackGeneration: Long, code: Int, reason: String) {
        if (closed || callbackGeneration != generation) return
        scheduleReconnect(IllegalStateException("Gateway disconnected ($code): $reason"))
    }

    @Synchronized
    private fun failed(callbackGeneration: Long, cause: Throwable) {
        if (closed || callbackGeneration != generation) return
        scheduleReconnect(cause)
    }

    @Synchronized
    private fun scheduleReconnect(cause: Throwable) {
        if (closed || state == GatewayConnectionState.WAITING_TO_RECONNECT) return
        transport?.close()
        transport = null
        val delay = reconnectPolicy.delayMillis(attempts, randomUnit())
        attempts += 1
        setState(GatewayConnectionState.WAITING_TO_RECONNECT)
        val scheduledGeneration = generation
        pendingReconnect = scheduler.schedule(delay) {
            synchronized(this) {
                if (!closed && generation == scheduledGeneration &&
                    state == GatewayConnectionState.WAITING_TO_RECONNECT
                ) {
                    pendingReconnect = null
                    connectNow()
                }
            }
        }
        listener.onFailure(cause)
    }

    private fun setState(next: GatewayConnectionState) {
        if (state == next) return
        state = next
        listener.onStateChanged(next)
    }

    @Synchronized
    override fun close() {
        if (closed) return
        closed = true
        generation += 1
        pendingReconnect?.cancel()
        pendingReconnect = null
        transport?.close()
        transport = null
        setState(GatewayConnectionState.STOPPED)
        scheduler.close()
    }
}
