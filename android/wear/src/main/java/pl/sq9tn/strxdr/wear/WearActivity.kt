// SPDX-License-Identifier: GPL-3.0-only
package pl.sq9tn.strxdr.wear

import android.os.Bundle
import android.view.HapticFeedbackConstants
import android.view.WindowManager
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.focusable
import androidx.compose.foundation.gestures.detectTapGestures
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.geometry.Size
import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.LinearOutSlowInEasing
import androidx.compose.animation.core.tween
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.input.rotary.onRotaryScrollEvent
import androidx.compose.ui.platform.LocalView
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.wear.compose.foundation.lazy.ScalingLazyColumn
import androidx.wear.compose.foundation.lazy.items
import androidx.wear.compose.material.*
import androidx.wear.compose.navigation.SwipeDismissableNavHost
import androidx.wear.compose.navigation.composable
import androidx.wear.compose.navigation.rememberSwipeDismissableNavController
import kotlinx.coroutines.delay
import kotlinx.coroutines.isActive
import pl.sq9tn.strxdr.core.Radio

private val Amber = Color(0xFFFFB23F)
private val Bg = Color(0xFF07080A)
private val Panel = Color(0xFF181A1D)
private val Dim = Color(0xFF8F8A80)
private val Red = Color(0xFFFF4D3D)
private val Green = Color(0xFF5FDC6A)
private val Txt = Color(0xFFE9E2D4)

/**
 * sTRXdr na zegarek Wear OS (przez telefon): częstotliwość, emisja, S-metr, koronka/pierścień = VFO (krok),
 * MENU (krok, pasmo, emisja, odsłuch), PTT tylko przytrzymaniem (beat co 150 ms, puszczenie / wyjście z aplikacji = odbiór).
 */
class WearActivity : ComponentActivity() {
    private lateinit var link: WearLink
    private var st by mutableStateOf(WState())
    private var held by mutableStateOf(false)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        link = WearLink(this) { st = it; if (held && !it.mine && it.why == "CUT") held = false }
        setContent { App() }
    }

    override fun onStart() { super.onStart(); link.start() }
    override fun onStop() { pttUp(); link.stop(); super.onStop() }
    override fun onPause() { pttUp(); super.onPause() }

    private fun pttDown(): String? {
        val why = blockText(st)
        if (why != null) return why
        held = true; window.addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON)
        link.cmd("ptt", "on" to true)
        return null
    }

    private fun pttUp() {
        if (!held) return
        held = false; window.clearFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON)
        link.cmd("ptt", "on" to false)
    }

    private fun blockText(s: WState): String? = when {
        !s.phone -> getString(R.string.no_phone)
        !s.link -> getString(R.string.open_phone)
        s.block == "TX_OFF" -> getString(R.string.tx_off)
        s.block == "REMOTE_OFF" -> getString(R.string.tx_remote_off)
        s.block == "NO_CAT" -> getString(R.string.tx_no_cat)
        s.block == "NO_HOST" -> getString(R.string.tx_no_host)
        s.block == "NO_HOST_TX" -> getString(R.string.tx_no_host_tx)
        s.block.isNotEmpty() -> getString(R.string.link_down)
        else -> null
    }

    @Composable
    private fun App() {
        MaterialTheme(colors = Colors(primary = Amber, onPrimary = Color.Black, background = Bg, surface = Panel, onSurface = Txt)) {
            val nav = rememberSwipeDismissableNavController()
            SwipeDismissableNavHost(navController = nav, startDestination = "main") {
                composable("main") { Main(onMenu = { nav.navigate("menu") }, onStep = { nav.navigate("steps") }) }
                composable("menu") { Menu(nav = { nav.navigate(it) }) }
                composable("steps") { Pick(Radio.STEPS.map { it.toString() to Radio.stepLabel(it) }, st.step.toString()) { link.cmd("step", "v" to it.toInt()); nav.popBackStack() } }
                composable("bands") { Pick(Radio.BANDS.map { it.code to it.name + " m" }, Radio.bandOf(st.fa)?.code ?: "") { link.cmd("band", "v" to it); nav.popBackStack() } }
                composable("modes") { Pick(Radio.MODE_KEYS, Radio.MODE_KEYS.firstOrNull { k -> Radio.modeName(st.md).startsWith(k.second) }?.first ?: "") { link.cmd("mode", "v" to it); nav.popBackStack() } }
            }
        }
    }

    @Composable
    private fun Main(onMenu: () -> Unit, onStep: () -> Unit) {
        val view = LocalView.current
        val fr = remember { FocusRequester() }
        var acc by remember { mutableFloatStateOf(0f) }
        var msg by remember { mutableStateOf<String?>(null) }
        LaunchedEffect(msg) { if (msg != null) { delay(2500); msg = null } }
        LaunchedEffect(st.at) { if (st.alert.isNotEmpty() && !held) { msg = "🔔 " + st.alert; view.performHapticFeedback(HapticFeedbackConstants.LONG_PRESS) } }
        LaunchedEffect(Unit) { fr.requestFocus() }
        LaunchedEffect(held) { while (held && isActive) { link.cmd("beat"); delay(150) } }
        val s = st
        Box(Modifier.fillMaxSize().background(if (s.tx) Brush.radialGradient(listOf(Color(0xFF3A1410), Bg)) else Brush.radialGradient(listOf(Panel, Bg)))
            .onRotaryScrollEvent { e ->
                acc += e.verticalScrollPixels
                val n = (acc / 36f).toInt()
                if (n != 0) { acc -= n * 36f; link.cmd("tune", "n" to n); view.performHapticFeedback(HapticFeedbackConstants.CLOCK_TICK) }
                true
            }.focusRequester(fr).focusable(), contentAlignment = Alignment.Center) {
            Column(horizontalAlignment = Alignment.CenterHorizontally, modifier = Modifier.fillMaxWidth().padding(horizontal = 14.dp)) {
                Text(when { s.tx -> stringResource(R.string.on_air); !s.phone -> stringResource(R.string.no_phone); s.conn -> stringResource(R.string.connecting)
                            !s.link -> stringResource(R.string.open_phone); else -> s.prof.ifEmpty { "sTRXdr" } },
                    color = if (s.tx) Red else Dim, fontSize = 11.sp, textAlign = TextAlign.Center, maxLines = 2, fontWeight = FontWeight.Bold)
                Row(verticalAlignment = Alignment.CenterVertically) {
                    Arrow("‹") { link.cmd("tune", "n" to -1) }
                    Text(Radio.fmtFreq(s.fa), color = Amber, fontSize = 23.sp, fontFamily = FontFamily.Monospace, fontWeight = FontWeight.Bold, maxLines = 1)
                    Arrow("›") { link.cmd("tune", "n" to 1) }
                }
                Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                    Text(Radio.modeName(s.md), color = Txt, fontSize = 13.sp, fontWeight = FontWeight.Bold)
                    Text(if (s.tx) "PO" else Radio.sText(s.sm), color = Dim, fontSize = 13.sp, fontFamily = FontFamily.Monospace)
                }
                SMeter(if (s.tx) s.po else s.sm)
                Spacer(Modifier.height(4.dp))
                Row(horizontalArrangement = Arrangement.spacedBy(6.dp), verticalAlignment = Alignment.CenterVertically) {
                    CompactChip(onClick = onStep, label = { Text(Radio.stepLabel(s.step), fontSize = 12.sp, color = Amber) },
                        colors = ChipDefaults.chipColors(backgroundColor = Color(0xFF2F2615)))
                    CompactChip(onClick = onMenu, label = { Text(stringResource(R.string.menu), fontSize = 12.sp) },
                        colors = ChipDefaults.chipColors(backgroundColor = Panel))
                }
                Spacer(Modifier.height(4.dp))
                Box(Modifier.size(width = 104.dp, height = 44.dp).clip(RoundedCornerShape(22.dp))
                    .background(if (held || s.mine) Red else Color(0xFF200A08)).border(2.dp, Red, RoundedCornerShape(22.dp))
                    .pointerInput(Unit) {
                        detectTapGestures(onPress = {
                            val why = pttDown()
                            if (why != null) { msg = why; view.performHapticFeedback(HapticFeedbackConstants.REJECT) }
                            else {
                                view.performHapticFeedback(HapticFeedbackConstants.LONG_PRESS)
                                try { tryAwaitRelease() } finally { pttUp(); view.performHapticFeedback(HapticFeedbackConstants.CLOCK_TICK) }
                            }
                        })
                    }, contentAlignment = Alignment.Center) {
                    Column(horizontalAlignment = Alignment.CenterHorizontally) {
                        Text("PTT", color = if (held || s.mine) Color.White else Color(0xFFFFB4A8), fontWeight = FontWeight.ExtraBold, fontSize = 15.sp, letterSpacing = 3.sp)
                        if (!held) Text(stringResource(R.string.hold), color = Color(0xFFFFB4A8), fontSize = 8.sp)
                    }
                }
            }
            msg?.let {
                Box(Modifier.fillMaxSize().background(Color(0xE6000000)).padding(24.dp), contentAlignment = Alignment.Center) {
                    Text(it, color = Txt, textAlign = TextAlign.Center, fontSize = 14.sp)
                }
            }
        }
    }

    @Composable
    private fun Arrow(t: String, onClick: () -> Unit) {
        Text(t, color = Amber, fontSize = 26.sp, modifier = Modifier.padding(horizontal = 4.dp).pointerInput(Unit) { detectTapGestures(onTap = { onClick() }) })
    }

    /** Płynny pasek (3.6): stan przychodzi najwyżej 5 razy na sekundę, więc pasek dojeżdża do nowej wartości – w górę szybciej, w dół łagodniej.
     *  Ruch czytany dopiero przy rysowaniu (drawBehind), bez układania ekranu od nowa – oszczędza baterię. */
    @Composable
    private fun SMeter(v: Int) {
        val f = v.coerceIn(0, 255) / 255f
        val shown = remember { Animatable(f) }
        LaunchedEffect(f) { shown.animateTo(f, tween(if (f > shown.value) 140 else 320, easing = LinearOutSlowInEasing)) }
        Box(Modifier.padding(top = 3.dp).width(120.dp).height(7.dp).clip(RoundedCornerShape(3.dp)).background(Color(0xFF111214)).border(1.dp, Color(0xFF2B2D31), RoundedCornerShape(3.dp))
            .drawBehind { drawRect(Brush.horizontalGradient(listOf(Green, Amber, Red)), size = Size(size.width * shown.value, size.height)) })
    }

    @Composable
    private fun Menu(nav: (String) -> Unit) {
        val s = st
        ScalingLazyColumn(Modifier.fillMaxSize()) {
            item { ListHeader { Text(stringResource(R.string.menu), color = Amber) } }
            item { Chip(onClick = { nav("steps") }, label = { Text(stringResource(R.string.step)) }, secondaryLabel = { Text(Radio.stepLabel(s.step)) }, modifier = Modifier.fillMaxWidth(), colors = ChipDefaults.secondaryChipColors()) }
            item { Chip(onClick = { nav("bands") }, label = { Text(stringResource(R.string.band)) }, secondaryLabel = { Text(Radio.bandOf(s.fa)?.let { it.name + " m" } ?: "—") }, modifier = Modifier.fillMaxWidth(), colors = ChipDefaults.secondaryChipColors()) }
            item { Chip(onClick = { nav("modes") }, label = { Text(stringResource(R.string.mode)) }, secondaryLabel = { Text(Radio.modeName(s.md)) }, modifier = Modifier.fillMaxWidth(), colors = ChipDefaults.secondaryChipColors()) }
            item {
                ToggleChip(checked = s.audio, onCheckedChange = { link.cmd("audio", "on" to it) }, label = { Text(stringResource(R.string.audio)) },
                    toggleControl = { Icon(imageVector = ToggleChipDefaults.switchIcon(s.audio), contentDescription = null) }, modifier = Modifier.fillMaxWidth())
            }
        }
    }

    @Composable
    private fun Pick(items: List<Pair<String, String>>, cur: String, onPick: (String) -> Unit) {
        val idx = items.indexOfFirst { it.first == cur }.coerceAtLeast(0)
        val state = androidx.wear.compose.foundation.lazy.rememberScalingLazyListState(initialCenterItemIndex = idx)
        ScalingLazyColumn(Modifier.fillMaxSize(), state = state) {
            items(items) { (v, label) ->
                Chip(onClick = { onPick(v) }, label = { Text(label, fontFamily = FontFamily.Monospace) }, modifier = Modifier.fillMaxWidth(),
                    colors = if (v == cur) ChipDefaults.primaryChipColors() else ChipDefaults.secondaryChipColors())
            }
        }
    }
}
