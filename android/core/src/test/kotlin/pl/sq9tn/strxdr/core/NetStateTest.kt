package pl.sq9tn.strxdr.core

import org.json.JSONObject
import org.junit.Assert.*
import org.junit.Test

class NetStateTest {
    @Test fun candidates() {
        assertEquals(listOf("http://100.64.1.2:8713", "http://100.64.1.2:8712"), Net.candidates("100.64.1.2"))
        assertEquals(listOf("http://192.168.1.5:9000"), Net.candidates(" 192.168.1.5:9000 "))
        assertEquals(listOf("https://pc.tail1.ts.net", "http://pc.tail1.ts.net:8713", "http://pc.tail1.ts.net:8712"), Net.candidates("pc.tail1.ts.net/"))
        assertEquals(listOf("https://pc.tail1.ts.net"), Net.candidates("https://pc.tail1.ts.net/m/"))
        assertTrue(Net.isTailscaleHost("100.101.2.3")); assertTrue(Net.isTailscaleHost("https://x.y.ts.net")); assertFalse(Net.isTailscaleHost("192.168.0.2"))
    }

    @Test fun stateApply() {
        var s = RadioState(link = true)
        s = s.apply(JSONObject("""{"type":"hello","id":"c7","version":"2.3.0"}"""))
        s = s.apply(JSONObject("""{"type":"status","rig":{"connected":true,"fa":14250000,"md":"2","sm":130,"tx":0},"ptt":{"on":true,"owner":"c7","since":1,"maxSec":120},"audio":{"host":true,"hostTx":true}}"""))
        assertEquals(14_250_000, s.fa); assertEquals("2", s.md); assertTrue(s.mine); assertEquals(120, s.pttMaxSec)
        assertEquals(TxBlock.TX_OFF, s.txBlock())
        s = s.apply(JSONObject("""{"type":"config","config":{"tx":{"enabled":true},"remote":{"allowTx":true}}}"""))
        assertNull(s.txBlock())
        s = s.apply(JSONObject("""{"type":"status","rig":{"connected":true,"fa":14250000,"md":"2"},"audio":{"host":false}}"""))
        assertEquals(TxBlock.NO_HOST, s.txBlock())
    }
}
