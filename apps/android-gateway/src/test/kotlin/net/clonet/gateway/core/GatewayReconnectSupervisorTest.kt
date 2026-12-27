package net.clonet.gateway.core

import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFalse
import kotlin.test.assertTrue

class GatewayReconnectSupervisorTest {
    @Test
    fun reconnectsAfterDisconnectAndResetsBackoffAfterSuccessfulConnection() {
        val scheduler = FakeScheduler()
        val transports = mutableListOf<FakeTransport>()
        val states = mutableListOf<GatewayConnectionState>()
        val failures = mutableListOf<Throwable>()
        val supervisor = GatewayReconnectSupervisor(
            transportFactory = { listener ->
                FakeTransport(listener).also { transports += it }
            },
            capabilities = { Capabilities(sms = true) },
            listener = recordingListener(states, failures),
            reconnectPolicy = ReconnectPolicy(baseDelayMillis = 100, maxDelayMillis = 800, jitterRatio = 0.0),
            scheduler = scheduler,
            randomUnit = { 0.5 },
        )

        supervisor.start()
        assertEquals(GatewayConnectionState.CONNECTING, supervisor.state())
        assertEquals(1, transports.size)
        assertTrue(transports[0].connectCalled)
        transports[0].emitConnected()
        assertEquals(GatewayConnectionState.CONNECTED, supervisor.state())
        assertTrue(supervisor.sendHeartbeat())

        transports[0].emitDisconnected()
        assertEquals(GatewayConnectionState.WAITING_TO_RECONNECT, supervisor.state())
        assertEquals(100L, scheduler.lastDelay)
        assertTrue(transports[0].closed)
        scheduler.runPending()

        assertEquals(2, transports.size)
        assertEquals(GatewayConnectionState.CONNECTING, supervisor.state())
        transports[1].emitConnected()
        assertEquals(GatewayConnectionState.CONNECTED, supervisor.state())

        transports[1].emitFailure(IllegalStateException("network lost"))
        assertEquals(100L, scheduler.lastDelay, "successful connection must reset backoff")
        assertEquals(GatewayConnectionState.WAITING_TO_RECONNECT, supervisor.state())
        supervisor.close()
        assertEquals(GatewayConnectionState.STOPPED, supervisor.state())
    }

    @Test
    fun staleCallbacksCannotReplaceCurrentConnectionOrScheduleExtraRetries() {
        val scheduler = FakeScheduler()
        val transports = mutableListOf<FakeTransport>()
        val supervisor = GatewayReconnectSupervisor(
            transportFactory = { listener -> FakeTransport(listener).also { transports += it } },
            capabilities = { Capabilities() },
            listener = recordingListener(),
            reconnectPolicy = ReconnectPolicy(baseDelayMillis = 50, maxDelayMillis = 500, jitterRatio = 0.0),
            scheduler = scheduler,
            randomUnit = { 0.5 },
        )

        supervisor.start()
        val stale = transports[0]
        stale.emitFailure(IllegalStateException("first failure"))
        assertEquals(1, scheduler.pendingCount)
        scheduler.runPending()
        val current = transports[1]
        current.emitConnected()
        stale.emitDisconnected()
        stale.emitConnected()
        assertEquals(GatewayConnectionState.CONNECTED, supervisor.state())
        assertEquals(0, scheduler.pendingCount)
        assertFalse(current.closed)

        supervisor.close()
        assertTrue(current.closed)
        assertEquals(0, scheduler.pendingCount)
    }

    @Test
    fun stopCancelsPendingReconnectAndPreventsFurtherConnections() {
        val scheduler = FakeScheduler()
        val transports = mutableListOf<FakeTransport>()
        val supervisor = GatewayReconnectSupervisor(
            transportFactory = { listener -> FakeTransport(listener).also { transports += it } },
            capabilities = { Capabilities() },
            listener = recordingListener(),
            scheduler = scheduler,
            randomUnit = { 0.5 },
        )

        supervisor.start()
        transports[0].emitDisconnected()
        supervisor.close()
        scheduler.runPending()
        assertEquals(1, transports.size)
        assertEquals(GatewayConnectionState.STOPPED, supervisor.state())
    }

    private fun recordingListener(
        states: MutableList<GatewayConnectionState> = mutableListOf(),
        failures: MutableList<Throwable> = mutableListOf(),
    ) = object : GatewayReconnectSupervisor.Listener {
        override fun onStateChanged(state: GatewayConnectionState) { states += state }
        override fun onServerMessage(message: GatewayServerMessage) = Unit
        override fun onFailure(cause: Throwable) { failures += cause }
    }

    private class FakeTransport(
        private val listener: GatewayManagedTransport.Listener,
    ) : GatewayManagedTransport {
        var connectCalled = false
        var closed = false

        override fun connect(capabilities: Capabilities): Boolean {
            connectCalled = true
            return true
        }

        override fun sendHeartbeat(): Boolean = !closed
        override fun sendCapabilities(capabilities: Capabilities): Boolean = !closed
        fun emitConnected() = listener.onConnected()
        fun emitDisconnected() = listener.onDisconnected(1006, "network lost")
        fun emitFailure(cause: Throwable) = listener.onFailure(cause)
        override fun close() { closed = true }
    }

    private class FakeScheduler : GatewayReconnectScheduler {
        private data class Task(val delay: Long, val callback: () -> Unit, var cancelled: Boolean = false)
        private val tasks = mutableListOf<Task>()
        var lastDelay: Long? = null
            private set
        val pendingCount: Int get() = tasks.count { !it.cancelled }

        override fun schedule(delayMillis: Long, task: () -> Unit): GatewayReconnectScheduler.Cancellation {
            val scheduled = Task(delayMillis, task)
            tasks += scheduled
            lastDelay = delayMillis
            return GatewayReconnectScheduler.Cancellation { scheduled.cancelled = true }
        }

        fun runPending() {
            val ready = tasks.filterNot { it.cancelled }
            tasks.clear()
            ready.forEach { it.callback() }
        }

        override fun close() {
            tasks.forEach { it.cancelled = true }
        }
    }
}
