package pl.sq9tn.strxdr.wear

import org.junit.Assert.*
import org.junit.Test

class WStateTest {
    @Test fun parse() {
        val j = """{"link":true,"conn":false,"cat":true,"fa":7074000,"md":"C","sm":200,"po":0,"tx":true,"mine":true,"since":1,"max":120,"step":500,"audio":true,"block":"","prof":"Dom","hasProf":true,"why":"","alert":"SQ9TN · 14.205"}"""
        val s = WState.parse(j.toByteArray(), 42)
        assertTrue(s.phone && s.link && s.cat && s.mine && s.audio)
        assertEquals(7_074_000, s.fa); assertEquals(500, s.step); assertEquals(120, s.max); assertEquals("Dom", s.prof); assertEquals(42, s.at); assertEquals("SQ9TN · 14.205", s.alert)
    }
}
