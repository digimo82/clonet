package net.clonet.gateway.core

import kotlin.math.min
import kotlin.math.pow

data class ReconnectPolicy(
    val baseDelayMillis: Long = 1_000,
    val maxDelayMillis: Long = 60_000,
    val jitterRatio: Double = 0.20,
) {
    init {
        require(baseDelayMillis > 0)
        require(maxDelayMillis >= baseDelayMillis)
        require(jitterRatio in 0.0..1.0)
    }

    fun delayMillis(attempt: Int, randomUnit: Double): Long {
        require(attempt >= 0)
        require(randomUnit in 0.0..1.0)

        val exponent = min(attempt, 30)
        val exponential = (baseDelayMillis.toDouble() * 2.0.pow(exponent))
            .coerceAtMost(maxDelayMillis.toDouble())
        val jitter = (randomUnit * 2.0 - 1.0) * jitterRatio
        return (exponential * (1.0 + jitter))
            .toLong()
            .coerceAtLeast(0)
            .coerceAtMost((maxDelayMillis * (1.0 + jitterRatio)).toLong())
    }
}
