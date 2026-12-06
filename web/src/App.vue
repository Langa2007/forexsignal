<script setup>
import { computed, onMounted, onUnmounted, ref } from 'vue'

const API = import.meta.env.VITE_API_BASE || 'http://localhost:8080'

// State
const symbol    = ref('XAU/USD')
const timeframe = ref('15m')
const signal    = ref(null)
const candles   = ref([])
const history   = ref([])
const pairs     = ref([])
const loading   = ref(false)
const error     = ref('')
const source    = ref('')
const providerName = ref('')
let   pollTimer = null

// Derived
const directionClass = computed(() => {
  const direction = signal.value?.direction
  if (direction === 'UP') return 'up'
  if (direction === 'DOWN') return 'down'
  return 'neutral'
})
const isJPY = computed(() => symbol.value.includes('JPY'))
const decimals = computed(() => isJPY.value ? 3 : symbol.value === 'XAU/USD' ? 3 : 5)
const fmt = n => Number(n || 0).toFixed(decimals.value)

const lastCandle  = computed(() => candles.value.length ? candles.value[candles.value.length - 1] : null)
const displayedPrice = computed(() => {
  const quote = signal.value?.current_price
  return Number.isFinite(quote) && quote > 0 ? quote : lastCandle.value?.close
})
const lastPrice = computed(() => displayedPrice.value ? fmt(displayedPrice.value) : '—')
const displayedPriceTimestamp = computed(() => signal.value?.current_price_timestamp || lastCandle.value?.time)
const candleChange = computed(() => {
  if (!lastCandle.value || !displayedPrice.value) return null
  const pct = ((displayedPrice.value - lastCandle.value.open) / lastCandle.value.open) * 100
  return { pct: pct.toFixed(symbol.value === 'XAU/USD' ? 3 : 2), up: pct >= 0 }
})

const chartCandles = computed(() => candles.value.slice(-64))
const chartMin = computed(() => chartCandles.value.length ? Math.min(...chartCandles.value.map(x => x.low)) : 0)
const chartMax = computed(() => chartCandles.value.length ? Math.max(...chartCandles.value.map(x => x.high)) : 1)
const chartSpan = computed(() => Math.max(chartMax.value - chartMin.value, 0.000001))
const chartY = price => ((chartMax.value - price) / chartSpan.value) * 100
const wickStyle = candle => {
  const top = chartY(candle.high)
  return { top: `${top}%`, height: `${Math.max(chartY(candle.low) - top, 1)}%` }
}
const bodyStyle = candle => {
  const top = chartY(Math.max(candle.open, candle.close))
  return { top: `${top}%`, height: `${Math.max(Math.abs(chartY(candle.open) - chartY(candle.close)), 1)}%` }
}

const confidencePct = computed(() => Math.round((signal.value?.predicted_up_probability || 0) * 100))
const signalStatus = computed(() => {
  const s = signal.value?.status
  if (s === 'stale_data') return 'STALE DATA'
  if (s === 'ok' || !s) return 'LIVE ANALYSIS'
  return s?.toUpperCase().replace('_', ' ') || 'ANALYSIS'
})

// API helpers
async function request(path) {
  const res = await fetch(`${API}${path}`)
  const body = await res.json()
  if (!res.ok) throw new Error(body.error || `API ${res.status}`)
  return body
}

async function loadPairs() {
  try {
    const list = await request('/api/v1/markets')
    pairs.value = list
  } catch { /* keep empty */ }
}

async function loadProvider() {
  try {
    const p = await request('/api/v1/providers')
    providerName.value = p.active || p.selected || ''
  } catch { /* ignore */ }
}

async function refresh() {
  loading.value = true
  error.value = ''
  try {
    const results = await Promise.allSettled([
      request(`/api/v1/market?symbol=${encodeURIComponent(symbol.value)}&timeframe=${timeframe.value}&limit=120`),
      request(`/api/v1/signals?symbol=${encodeURIComponent(symbol.value)}&timeframe=${timeframe.value}`),
      request('/api/v1/signals/latest?limit=14'),
    ])
    const failures = []
    if (results[0].status === 'fulfilled') {
      candles.value = results[0].value.candles || []
      source.value = results[0].value.source || ''
    } else {
      candles.value = []
      source.value = ''
      failures.push(`Market data: ${results[0].reason.message}`)
    }
    if (results[1].status === 'fulfilled') {
      signal.value = results[1].value
    } else {
      signal.value = null
      failures.push(`Prediction: ${results[1].reason.message}`)
    }
    if (results[2].status === 'fulfilled') {
      history.value = results[2].value || []
    } else {
      failures.push(`History: ${results[2].reason.message}`)
    }
    error.value = failures.join(' · ')
  } catch (e) {
    error.value = e.message
  } finally {
    loading.value = false
  }
}

function startPoll() {
  const ms = { '1m': 60_000, '5m': 90_000, '15m': 180_000, '30m': 240_000, '1h': 360_000, '4h': 900_000, '1d': 3_600_000 }
  clearInterval(pollTimer)
  pollTimer = setInterval(refresh, ms[timeframe.value] ?? 180_000)
}

function onTimeframeChange() { refresh(); startPoll() }

onMounted(async () => {
  await Promise.all([loadPairs(), loadProvider()])
  if (!pairs.value.includes(symbol.value) && pairs.value.length) symbol.value = pairs.value[0]
  await refresh()
  startPoll()
})
onUnmounted(() => clearInterval(pollTimer))
</script>

<template>
  <main class="shell">

    <!-- ── Top bar ── -->
    <header class="topbar">
      <div class="brand">
        <div class="mark">FX</div>
        <div>
          <strong>Signal Lab</strong>
          <small>FOREX RESEARCH TERMINAL</small>
        </div>
      </div>
      <div class="topbar-right">
        <span v-if="providerName" class="provider-badge">
          <span class="dot-green"></span>{{ providerName }}
        </span>
        <span class="live-status">
          <span class="dot" :class="loading ? 'blink' : ''"></span>
          {{ loading ? 'Fetching…' : 'Live feed' }}
        </span>
        <button class="refresh" @click="refresh" :disabled="loading">↻ Refresh</button>
      </div>
    </header>

    <!-- ── Controls ── -->
    <section class="controls panel">
      <label>Pair
        <select v-model="symbol" @change="refresh">
          <option v-for="p in pairs" :key="p">{{ p }}</option>
        </select>
      </label>
      <label>Timeframe
        <select v-model="timeframe" @change="onTimeframeChange">
          <option value="1m">1 min</option>
          <option value="5m">5 min</option>
          <option value="15m">15 min</option>
          <option value="30m">30 min</option>
          <option value="1h">1 hour</option>
          <option value="4h">4 hours</option>
          <option value="1d">Daily</option>
        </select>
      </label>
      <div class="price-block">
        <small>
          {{ signal?.current_price_is_quote ? 'LIVE QUOTE' : `${timeframe} CANDLE CLOSE` }}
          <span v-if="displayedPriceTimestamp">· {{ new Date(displayedPriceTimestamp).toLocaleString() }}</span>
        </small>
        <strong class="price-val">{{ lastPrice }}</strong>
        <span v-if="candleChange" class="price-chg" :class="candleChange.up ? 'up' : 'down'">
          {{ candleChange.up ? '▲' : '▼' }} {{ candleChange.pct }}%
        </span>
      </div>
    </section>

    <!-- ── Error banner ── -->
    <p v-if="error" class="error">⚠ {{ error }}</p>

    <!-- ── Main grid ── -->
    <section class="grid">

      <!-- Signal card -->
      <article class="panel signal-card">
        <div class="section-head">
          <div>
            <p class="eyebrow">NEXT-CANDLE PREDICTION</p>
            <h2>{{ symbol }}</h2>
          </div>
          <span class="badge" :class="directionClass">{{ signal?.direction || 'WAIT' }}</span>
        </div>

        <div class="signal-main">
          <div class="conf-block">
            <small>P(up next candle)</small>
            <div class="confidence">
              {{ confidencePct }}<span>%</span>
            </div>
            <div class="conf-bar">
              <div class="conf-fill" :style="{ width: confidencePct + '%' }" :class="directionClass"></div>
            </div>
          </div>
          <div class="signal-note">
            <span class="status-tag" :class="signal?.status">{{ signalStatus }}</span>
            <p>{{ signal?.analysis?.[0] || 'Waiting for prediction…' }}</p>
          </div>
        </div>

        <div class="levels">
          <div><small>ENTRY</small><strong>{{ signal?.direction === 'NO_TRADE' ? '—' : fmt(signal?.entry) }}</strong></div>
          <div><small>STOP LOSS</small><strong class="sl">{{ signal?.direction === 'NO_TRADE' ? '—' : fmt(signal?.stop_loss) }}</strong></div>
          <div><small>TAKE PROFIT</small><strong class="tp">{{ signal?.direction === 'NO_TRADE' ? '—' : fmt(signal?.take_profit) }}</strong></div>
          <div><small>R:R</small><strong>{{ signal?.direction === 'NO_TRADE' ? '—' : `1:${Number(signal?.risk_reward_ratio || 0).toFixed(1)}` }}</strong></div>
        </div>

        <div class="warning">
          <b>NOT FINANCIAL ADVICE</b>
          <p>{{ signal?.dyor_disclaimer || 'This is a research tool. Model probabilities are not calibrated or guaranteed. Always apply your own analysis before trading.' }}</p>
        </div>
      </article>

      <!-- Chart card -->
      <article class="panel chart-card">
        <div class="section-head">
          <div>
            <p class="eyebrow">PRICE STRUCTURE</p>
            <h2>{{ timeframe }} candles</h2>
          </div>
          <span class="muted">{{ candles.length }} bars · {{ source }}</span>
        </div>

        <div class="chart">
          <div v-if="candles.length" class="bars">
            <div
              v-for="(c, i) in chartCandles"
              :key="c.time + i"
              class="bar"
              :class="c.close >= c.open ? 'up' : 'down'"
              :title="`${new Date(c.time).toLocaleString()} · O ${fmt(c.open)} H ${fmt(c.high)} L ${fmt(c.low)} C ${fmt(c.close)}`"
            >
              <span class="wick" :style="wickStyle(c)"></span>
              <span class="candle-body" :style="bodyStyle(c)"></span>
            </div>
          </div>
          <div v-else class="empty">No candle data</div>
        </div>
        <div class="chart-labels">
          <span>{{ candles.length ? new Date(candles[0]?.time).toLocaleDateString() : 'Older' }}</span>
          <span>Now</span>
        </div>

        <div class="stats">
          <div><small>RSI (14)</small><strong>{{ Number(signal?.rsi || 0).toFixed(1) }}</strong></div>
          <div><small>EMA 9</small><strong>{{ fmt(signal?.ema_fast) }}</strong></div>
          <div><small>EMA 21</small><strong>{{ fmt(signal?.ema_slow) }}</strong></div>
          <div><small>ATR</small><strong>{{ fmt(signal?.atr) }}</strong></div>
        </div>
      </article>
    </section>

    <!-- ── Signal history ── -->
    <section class="panel history">
      <div class="section-head">
        <div>
          <p class="eyebrow">SIGNAL LOG</p>
          <h2>Recent predictions</h2>
        </div>
        <span class="muted">PostgreSQL · last 14</span>
      </div>
      <div class="table-wrap">
        <table>
          <thead>
            <tr>
              <th>PAIR</th>
              <th>HORIZON</th>
              <th>FORECAST</th>
              <th>P(UP)</th>
              <th>SOURCE</th>
              <th>TIME</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="item in history" :key="item.id">
              <td>{{ item.symbol }}</td>
              <td>{{ item.forecast_horizon?.replace('_', ' ') || 'next candle' }}</td>
              <td><span class="badge" :class="item.direction.toLowerCase()">{{ item.direction }}</span></td>
              <td>{{ Math.round(item.predicted_up_probability * 100) }}%</td>
              <td>{{ item.data_source }}</td>
              <td>{{ new Date(item.generated_at).toLocaleTimeString() }}</td>
            </tr>
            <tr v-if="!history.length">
              <td colspan="6" class="empty">No signals yet — generate one above.</td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>

    <footer>
      <span>Signal Lab · Research build</span>
      <span>Market data may be delayed. Validate before any trade decision.</span>
    </footer>
  </main>
</template>
