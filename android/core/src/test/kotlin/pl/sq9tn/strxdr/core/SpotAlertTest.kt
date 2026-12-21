package pl.sq9tn.strxdr.core

import org.json.JSONObject
import org.junit.Assert.*
import org.junit.Test

class SpotAlertTest {
    @Test fun parse() {
        val a = SpotAlert.parse(JSONObject("""{"type":"alert","c":"SQ9TN","f":14205000,"md":"PHONE","b":"20m"}"""))!!
        assertEquals("SQ9TN", a.call); assertEquals(14_205_000, a.hz)
        assertEquals("SQ9TN · " + Radio.fmtFreq(14_205_000) + " MHz · PHONE", a.text())
        assertNull(SpotAlert.parse(JSONObject("""{"type":"toast","c":"SQ9TN","f":1}""")))
        assertNull(SpotAlert.parse(JSONObject("""{"type":"alert","c":"","f":14205000}""")))
    }
}
