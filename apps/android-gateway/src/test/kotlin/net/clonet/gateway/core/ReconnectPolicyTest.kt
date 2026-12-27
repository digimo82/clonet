package net.clonet.gateway.core

import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFailsWith
import kotlin.test.assertTrue

class ReconnectPolicyTest {
    private val policy = ReconnectPolicy()

    @Test
    fun appliesExponentialDelayAndCapsBaseDelay() {
        assertEquals(1_000, policy.delayMillis(attempt = 0, randomUnit = 0.5))
        assertEquals(2_000, policy.delayMillis(attempt = 1, randomUnit = 0.5))
        assertEquals(60_000, policy.delayMillis(attempt = 10, randomUnit = 0.5))
    }

    @Test
    fun appliesBoundedSymmetricJitter() {
        assertEquals(800, policy.delayMillis(attempt = 0, randomUnit = 0.0))
        assertEquals(1_200, policy.delayMillis(attempt = 0, randomUnit = 1.0))
        assertTrue(policy.delayMillis(attempt = 20, randomUnit = 1.0) <= 72_000)
    }

    @Test
    fun rejectsInvalidAttemptsAndRandomValues() {
        assertFailsWith<IllegalArgumentException> { policy.delayMillis(-1, 0.5) }
        assertFailsWith<IllegalArgumentException> { policy.delayMillis(0, 1.1) }
    }
}
