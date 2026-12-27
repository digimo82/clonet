package net.clonet.gateway

import net.clonet.gateway.core.GatewayEnrollmentConfig
import okhttp3.Call
import okhttp3.Callback
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import okhttp3.Response
import org.json.JSONObject
import java.io.IOException
import java.util.concurrent.TimeUnit

data class EnrolledGateway(
    val deviceId: String,
    val deviceName: String,
    val credential: String,
)

object GatewayEnrollmentClient {
    private val client = OkHttpClient.Builder()
        .connectTimeout(10, TimeUnit.SECONDS)
        .readTimeout(20, TimeUnit.SECONDS)
        .callTimeout(30, TimeUnit.SECONDS)
        .followRedirects(false)
        .followSslRedirects(false)
        .retryOnConnectionFailure(false)
        .build()

    fun enroll(
        config: GatewayEnrollmentConfig,
        token: String,
        name: String,
        callback: (Result<EnrolledGateway>) -> Unit,
    ): Call {
        val requestJson = JSONObject().put("token", token).put("name", name).toString()
        val body = requestJson.toRequestBody("application/json; charset=utf-8".toMediaType())
        val request = Request.Builder()
            .url(config.consumeEndpoint.toASCIIString())
            .header("Cache-Control", "no-store")
            .post(body)
            .build()

        return client.newCall(request).also { call ->
            call.enqueue(object : Callback {
                override fun onFailure(call: Call, e: IOException) {
                    callback(Result.failure(IllegalStateException("Could not reach the CLONET API", e)))
                }

                override fun onResponse(call: Call, response: Response) {
                    val result: Result<EnrolledGateway> = response.use {
                        if (it.code != 201) {
                            Result.failure(IllegalStateException("Enrollment was rejected (HTTP " + it.code + ")"))
                        } else {
                            runCatching {
                                val payload = JSONObject(it.body?.string() ?: error("Empty enrollment response"))
                                val id = payload.getString("id").trim()
                                val deviceName = payload.getString("name").trim()
                                val credential = payload.getString("credential").trim()
                                require(id.isNotEmpty() && deviceName.isNotEmpty() && credential.isNotEmpty()) {
                                    "Enrollment response is incomplete"
                                }
                                EnrolledGateway(id, deviceName, credential)
                            }
                        }
                    }
                    callback(result)
                }
            })
        }
    }
}
