package net.clonet.gateway

import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.app.Service
import android.content.Intent
import android.content.pm.ServiceInfo
import android.os.Build
import android.os.IBinder
import net.clonet.gateway.core.Capabilities
import net.clonet.gateway.core.GatewayConnectionConfig
import net.clonet.gateway.core.GatewayConnectionState
import net.clonet.gateway.core.GatewayReconnectSupervisor
import net.clonet.gateway.core.GatewayServerMessage
import net.clonet.gateway.core.GatewayWebSocketTransport

class GatewayForegroundService : Service() {
    private var supervisor: GatewayReconnectSupervisor? = null
    private val credentialStore by lazy { GatewayCredentialStore(this) }
    private val notificationManager by lazy { getSystemService(NotificationManager::class.java) }

    override fun onCreate() {
        super.onCreate()
        createNotificationChannel()
    }

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        when (intent?.action) {
            ACTION_STOP -> {
                stopGateway()
                stopSelf(startId)
                return START_NOT_STICKY
            }
            ACTION_START -> {
                supervisor?.close()
                supervisor = null
                startGateway()
            }
            null -> startGateway()
            else -> stopSelf(startId)
        }
        return START_STICKY
    }

    private fun startGateway() {
        if (supervisor != null) return
        startAsForeground("Starting secure gateway connection")
        val endpoint = GatewayServiceController.endpoint(this)
        val credential = try { credentialStore.read() } catch (_: IllegalStateException) { null }
        if (endpoint == null || credential == null) {
            stopForeground(STOP_FOREGROUND_REMOVE)
            stopSelf()
            return
        }

        val config = try {
            GatewayConnectionConfig(endpoint, credential)
        } catch (_: IllegalArgumentException) {
            credentialStore.clear()
            stopForeground(STOP_FOREGROUND_REMOVE)
            stopSelf()
            return
        }

        supervisor = GatewayReconnectSupervisor(
            transportFactory = { listener -> GatewayWebSocketTransport(config, listener) },
            capabilities = { Capabilities() },
            listener = object : GatewayReconnectSupervisor.Listener {
                override fun onStateChanged(state: GatewayConnectionState) {
                    updateNotification(
                        when (state) {
                            GatewayConnectionState.STOPPED -> "Gateway stopped"
                            GatewayConnectionState.CONNECTING -> "Connecting securely"
                            GatewayConnectionState.CONNECTED -> "Gateway connected"
                            GatewayConnectionState.WAITING_TO_RECONNECT -> "Connection interrupted; retrying"
                        },
                    )
                }
                override fun onServerMessage(message: GatewayServerMessage) = Unit
                override fun onFailure(cause: Throwable) { updateNotification("Connection issue; retry scheduled") }
            },
        ).also { it.start() }
    }

    private fun stopGateway() {
        supervisor?.close()
        supervisor = null
        stopForeground(STOP_FOREGROUND_REMOVE)
    }

    private fun startAsForeground(status: String) {
        val notification = buildNotification(status)
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
            startForeground(NOTIFICATION_ID, notification, ServiceInfo.FOREGROUND_SERVICE_TYPE_CONNECTED_DEVICE)
        } else {
            startForeground(NOTIFICATION_ID, notification)
        }
    }

    private fun updateNotification(status: String) {
        notificationManager.notify(NOTIFICATION_ID, buildNotification(status))
    }

    private fun buildNotification(status: String): Notification {
        val stopIntent = PendingIntent.getService(
            this,
            STOP_REQUEST_CODE,
            Intent(this, GatewayForegroundService::class.java).setAction(ACTION_STOP),
            PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE,
        )
        return Notification.Builder(this, CHANNEL_ID)
            .setSmallIcon(android.R.drawable.stat_sys_upload)
            .setContentTitle("CLONET Gateway")
            .setContentText(status)
            .setCategory(Notification.CATEGORY_SERVICE)
            .setOngoing(true)
            .addAction(Notification.Action.Builder(android.R.drawable.ic_media_pause, "Stop", stopIntent).build())
            .build()
    }

    private fun createNotificationChannel() {
        notificationManager.createNotificationChannel(
            NotificationChannel(CHANNEL_ID, "CLONET Gateway", NotificationManager.IMPORTANCE_LOW).apply {
                description = "Secure connection status for this CLONET Gateway"
            },
        )
    }

    override fun onBind(intent: Intent?): IBinder? = null

    override fun onDestroy() {
        supervisor?.close()
        supervisor = null
        super.onDestroy()
    }

    companion object {
        const val ACTION_START = "net.clonet.gateway.action.START"
        const val ACTION_STOP = "net.clonet.gateway.action.STOP"
        private const val CHANNEL_ID = "clonet_gateway_connection"
        private const val NOTIFICATION_ID = 4101
        private const val STOP_REQUEST_CODE = 4102
    }
}
