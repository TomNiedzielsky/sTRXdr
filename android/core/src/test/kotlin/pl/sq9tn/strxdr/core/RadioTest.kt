package pl.sq9tn.strxdr.core

import org.junit.Assert.*
import org.junit.Test

class RadioTest {
    @Test fun fmt() { assertEquals("14.250.000", Radio.fmtFreq(14_250_000)); assertEquals("7.074.000", Radio.fmtFreq(7_074_000)); assertEquals("0.475.000", Radio.fmtFreq(475_000)) }
    @Test fun step() {
        assertEquals(14_250_100, Radio.stepTune(14_250_000, 100, 1))
        assertEquals(14_250_000, Radio.stepTune(14_250_040, 100, 0))
        assertEquals(14_249_000, Radio.stepTune(14_250_030, 1000, -1))
        assertEquals(Radio.MIN_HZ, Radio.stepTune(40_000, 100_000, -5))
        assertEquals(1000, Radio.nextStep(500, 1)); assertEquals(10, Radio.nextStep(10, -1)); assertEquals(100000, Radio.nextStep(100000, 1))
        assertEquals("5 kHz", Radio.stepLabel(5000)); assertEquals("50 Hz", Radio.stepLabel(50))
    }
    @Test fun bands() {
        assertEquals("20", Radio.bandOf(14_074_000)!!.name)
        assertEquals("17", Radio.bandStep(14_074_000, 1).name); assertEquals("30", Radio.bandStep(14_074_000, -1).name)
        assertEquals("15", Radio.bandStep(19_000_000, 1).name); assertEquals("17", Radio.bandStep(19_000_000, -1).name)
        assertEquals("6", Radio.bandStep(50_100_000, 1).name)
    }
    @Test fun smeter() { assertEquals("S0", Radio.sText(0)); assertEquals("S9", Radio.sText(130)); assertEquals("S9+60", Radio.sText(255)) }

    @Test fun voiceSearch() {
        assertEquals(Radio.Search(band = "05"), Radio.parseSearch("20"))
        assertEquals(Radio.Search(hz = 14_250_000), Radio.parseSearch("14.250"))
        assertEquals(Radio.Search(hz = 7_074_000, mode = "C"), Radio.parseSearch("7074 data"))
        assertEquals(Radio.Search(mode = "2"), Radio.parseSearch("usb"))
        assertEquals(Radio.Search(), Radio.parseSearch(""))
    }
}
