(function () {
  'use strict';

  var MONTHS_SHORT = ['Jan', 'Feb', 'Mar', 'Apr', 'Mei', 'Jun', 'Jul', 'Agu', 'Sep', 'Okt', 'Nov', 'Des'];
  var MONTHS_LONG = ['Januari', 'Februari', 'Maret', 'April', 'Mei', 'Juni', 'Juli', 'Agustus', 'September', 'Oktober', 'November', 'Desember'];
  var PRESET_LABELS = {
    today: 'Hari ini',
    '7d': '7 hari',
    '30d': '30 hari',
    month: 'Bulan ini',
    lastmonth: 'Bulan lalu',
    custom: 'Rentang bebas'
  };
  var EVENT_LABELS = {
    opening: 'Saldo awal',
    reset: 'Reset',
    wrap: 'Wrap',
    error: 'Error',
    recovery: 'Pulih'
  };

  var state = {
    status: null,
    settings: null,
    usage: null,
    daily: null,
    hourly: null,
    monthly: null,
    quota: null,
    range: { start: '', end: '' },
    preset: 'today',
    hourlyDate: '',
    today: '',
    timezone: 'Asia/Jakarta',
    refreshTimer: null,
    resizeTimer: null,
    formSignature: '',
    savingQuota: false
  };

  function $(id) {
    return document.getElementById(id);
  }

  function pad2(n) {
    return n < 10 ? '0' + n : String(n);
  }

  function formatDecimal(value, digits) {
    if (!isFinite(value)) {
      return '0';
    }
    var s = Number(value).toFixed(digits);
    if (s.indexOf('.') >= 0) {
      s = s.replace(/0+$/, '').replace(/\.$/, '');
    }
    if (s === '' || s === '-0') {
      s = '0';
    }
    return s.replace('.', ',');
  }

  function formatBytes(n) {
    n = Number(n);
    if (!isFinite(n) || n <= 0) {
      return '0 B';
    }
    if (n < 1000) {
      return Math.round(n) + ' B';
    }
    var units = ['B', 'KB', 'MB', 'GB', 'TB'];
    var value = n;
    var unit = 0;
    while (value >= 1000 && unit < units.length - 1) {
      value /= 1000;
      unit += 1;
    }
    var rounded = Math.round(value * 100) / 100;
    while (rounded >= 1000 && unit < units.length - 1) {
      rounded /= 1000;
      unit += 1;
    }
    return formatDecimal(rounded, 2) + ' ' + units[unit];
  }

  function formatMbps(v) {
    v = Number(v);
    if (!isFinite(v) || v <= 0) {
      return '0 Mbps';
    }
    return formatDecimal(Math.round(v * 100) / 100, 2) + ' Mbps';
  }

  function formatPercent(v) {
    v = Number(v);
    if (!isFinite(v) || v < 0) {
      return '0%';
    }
    return formatDecimal(Math.round(v * 10) / 10, 1) + '%';
  }

  function formatDateID(dateStr) {
    if (!dateStr || dateStr.length < 10) {
      return '-';
    }
    var y = Number(dateStr.slice(0, 4));
    var m = Number(dateStr.slice(5, 7));
    var d = Number(dateStr.slice(8, 10));
    if (!y || !m || !d) {
      return dateStr;
    }
    return d + ' ' + MONTHS_SHORT[m - 1] + ' ' + y;
  }

  function formatMonthID(monthStr) {
    if (!monthStr || monthStr.length < 7) {
      return '-';
    }
    var y = Number(monthStr.slice(0, 4));
    var m = Number(monthStr.slice(5, 7));
    return MONTHS_SHORT[m - 1] + ' ' + y;
  }

  function formatMonthLongID(monthStr) {
    if (!monthStr || monthStr.length < 7) {
      return '-';
    }
    var y = Number(monthStr.slice(0, 4));
    var m = Number(monthStr.slice(5, 7));
    return MONTHS_LONG[m - 1] + ' ' + y;
  }

  function formatDateTime(iso) {
    if (!iso) {
      return '-';
    }
    var d = new Date(iso);
    if (isNaN(d.getTime())) {
      return iso;
    }
    try {
      return new Intl.DateTimeFormat('id-ID', {
        dateStyle: 'medium',
        timeStyle: 'medium',
        timeZone: state.timezone || 'Asia/Jakarta'
      }).format(d);
    } catch (e) {
      return d.toLocaleString('id-ID');
    }
  }

  function formatDateTimeShort(iso) {
    if (!iso) {
      return '-';
    }
    var d = new Date(iso);
    if (isNaN(d.getTime())) {
      return iso;
    }
    try {
      return new Intl.DateTimeFormat('id-ID', {
        dateStyle: 'medium',
        timeStyle: 'short',
        timeZone: state.timezone || 'Asia/Jakarta'
      }).format(d);
    } catch (e) {
      return d.toLocaleString('id-ID');
    }
  }

  function formatDuration(seconds) {
    var s = Number(seconds);
    if (!isFinite(s) || s <= 0) {
      return '-';
    }
    if (s < 60) {
      return formatDecimal(s, 1) + ' detik';
    }
    var m = s / 60;
    if (m < 60) {
      return formatDecimal(m, 1) + ' menit';
    }
    return formatDecimal(m / 60, 1) + ' jam';
  }

  function addDays(dateStr, delta) {
    var parts = dateStr.split('-');
    var d = new Date(Date.UTC(Number(parts[0]), Number(parts[1]) - 1, Number(parts[2]) + delta));
    return d.getUTCFullYear() + '-' + pad2(d.getUTCMonth() + 1) + '-' + pad2(d.getUTCDate());
  }

  function monthStart(dateStr) {
    return dateStr.slice(0, 7) + '-01';
  }

  function monthEnd(dateStr) {
    var y = Number(dateStr.slice(0, 4));
    var m = Number(dateStr.slice(5, 7));
    var last = new Date(Date.UTC(y, m, 0)).getUTCDate();
    return dateStr.slice(0, 7) + '-' + pad2(last);
  }

  function previousMonthRange(dateStr) {
    var y = Number(dateStr.slice(0, 4));
    var m = Number(dateStr.slice(5, 7));
    var py = m === 1 ? y - 1 : y;
    var pm = m === 1 ? 12 : m - 1;
    var prefix = py + '-' + pad2(pm);
    var last = new Date(Date.UTC(py, pm, 0)).getUTCDate();
    return { start: prefix + '-01', end: prefix + '-' + pad2(last) };
  }

  function computePresetRange(preset, today) {
    switch (preset) {
      case 'today':
        return { start: today, end: today };
      case '7d':
        return { start: addDays(today, -6), end: today };
      case '30d':
        return { start: addDays(today, -29), end: today };
      case 'month':
        return { start: monthStart(today), end: today };
      case 'lastmonth':
        return previousMonthRange(today);
      default:
        return state.range.start && state.range.end ? { start: state.range.start, end: state.range.end } : { start: today, end: today };
    }
  }

  async function api(path, options) {
    var opts = Object.assign({ cache: 'no-store', credentials: 'same-origin' }, options || {});
    var res;
    try {
      res = await fetch(path, opts);
    } catch (e) {
      throw new Error('tidak dapat terhubung ke server WanMeter');
    }
    if (!res.ok) {
      var message = 'HTTP ' + res.status;
      var code = '';
      try {
        var body = await res.json();
        if (body && body.error) {
          if (body.error.message) {
            message = body.error.message;
          }
          if (body.error.code) {
            code = body.error.code;
          }
        }
      } catch (e2) {
        // keep default message
      }
      var err = new Error(message);
      err.status = res.status;
      err.code = code;
      throw err;
    }
    return res.json();
  }

  function showGlobalError(err) {
    var el = $('global-error');
    if (!err) {
      el.hidden = true;
      el.textContent = '';
      return;
    }
    var msg = err.message || 'kesalahan tidak dikenal';
    if (err.status === 401) {
      msg = 'Autentikasi diperlukan. Muat ulang halaman dan masukkan token/kredensial yang benar.';
    }
    el.textContent = 'Gagal memuat data: ' + msg + '. Data terakhir yang tersimpan tetap ditampilkan bila tersedia.';
    el.hidden = false;
  }

  function showToast(text) {
    var el = $('toast');
    el.textContent = text;
    el.hidden = false;
    clearTimeout(showToast.timer);
    showToast.timer = setTimeout(function () {
      el.hidden = true;
    }, 3200);
  }

  function setText(id, text) {
    var el = $(id);
    if (el) {
      el.textContent = text;
    }
  }

  function setMetric(id, value, hasData) {
    var el = $(id);
    if (!el) {
      return;
    }
    if (hasData) {
      el.textContent = formatBytes(value);
      el.classList.remove('no-data');
    } else {
      el.textContent = 'Belum ada data';
      el.classList.add('no-data');
    }
  }

  function setSplit(idPrefix, totals, hasData) {
    setText(idPrefix + '-download', hasData ? formatBytes(totals.received) : '-');
    setText(idPrefix + '-upload', hasData ? formatBytes(totals.sent) : '-');
  }

  async function refreshAll(initial) {
    var status = await api('/api/status');
    state.status = status;
    var newToday = status.local_date || state.today;
    if (!state.today && newToday) {
      state.today = newToday;
      state.preset = 'today';
      state.range = computePresetRange('today', newToday);
      state.hourlyDate = newToday;
    } else if (newToday && newToday !== state.today) {
      var oldToday = state.today;
      state.today = newToday;
      if (state.preset !== 'custom') {
        state.range = computePresetRange(state.preset, newToday);
      }
      if (state.hourlyDate === oldToday || !state.hourlyDate) {
        state.hourlyDate = newToday;
      }
    }
    state.timezone = status.timezone || state.timezone;
    var qs = 'start=' + encodeURIComponent(state.range.start) + '&end=' + encodeURIComponent(state.range.end);
    var hourDate = state.hourlyDate || state.today;
    var results = await Promise.all([
      api('/api/usage?' + qs),
      api('/api/usage/daily?' + qs),
      api('/api/usage/hourly?date=' + encodeURIComponent(hourDate)),
      api('/api/usage/monthly'),
      api('/api/settings'),
      api('/api/quota')
    ]);
    state.usage = results[0];
    state.daily = results[1];
    state.hourly = results[2];
    state.monthly = results[3];
    state.settings = results[4];
    state.quota = results[5];
    showGlobalError(null);
    renderAll();
    if (initial) {
      scheduleRefresh(status.poll_interval_seconds);
    }
  }

  async function loadRange() {
    var qs = 'start=' + encodeURIComponent(state.range.start) + '&end=' + encodeURIComponent(state.range.end);
    var hourDate = state.hourlyDate || state.today;
    var results = await Promise.all([
      api('/api/usage?' + qs),
      api('/api/usage/daily?' + qs),
      api('/api/usage/hourly?date=' + encodeURIComponent(hourDate))
    ]);
    state.usage = results[0];
    state.daily = results[1];
    state.hourly = results[2];
    showGlobalError(null);
    renderAll();
  }

  async function loadHourly() {
    var hourDate = state.hourlyDate || state.today;
    state.hourly = await api('/api/usage/hourly?date=' + encodeURIComponent(hourDate));
    renderHourlyChart();
  }

  function scheduleRefresh(seconds) {
    clearTimeout(state.refreshTimer);
    var s = Number(seconds);
    if (!isFinite(s) || s < 10) {
      s = 60;
    }
    var delay = Math.max(15000, s * 1000);
    state.refreshTimer = setTimeout(async function () {
      try {
        await refreshAll(false);
      } catch (e) {
        showGlobalError(e);
      } finally {
        scheduleRefresh(state.status && state.status.poll_interval_seconds ? state.status.poll_interval_seconds : 60);
      }
    }, delay);
  }

  function renderAll() {
    renderStatus();
    renderSummary();
    renderOpening();
    renderPeriod();
    renderQuotaForm(false);
    renderQuotaDisplay();
    renderMonthlyList();
    renderCharts();
    renderFooter();
    updateExportLink();
  }

  function renderStatus() {
    var st = state.status;
    if (!st) {
      return;
    }
    var stateName = st.collector_state || 'no_data';
    var pill = $('collector-pill');
    var pillText = $('collector-pill-text');
    var badge = $('status-badge');
    var subtitle = $('status-subtitle');
    var stateTitle = 'Memuat';
    var pillClass = 'loading';
    var badgeClass = 'badge-neutral';
    if (stateName === 'ok') {
      stateTitle = 'Collector sehat';
      pillClass = 'ok';
      badgeClass = 'badge-ok';
    } else if (stateName === 'error') {
      stateTitle = 'Collector error';
      pillClass = 'error';
      badgeClass = 'badge-danger';
    } else if (stateName === 'stale') {
      stateTitle = 'Data collector basi';
      pillClass = 'stale';
      badgeClass = 'badge-warn';
    } else {
      stateTitle = 'Menunggu sampel pertama';
      pillClass = 'loading';
      badgeClass = 'badge-neutral';
    }
    pill.dataset.state = pillClass;
    pillText.textContent = stateTitle;
    badge.textContent = stateTitle;
    badge.className = 'badge ' + badgeClass;
    subtitle.textContent = 'Polling setiap ' + formatDuration(st.poll_interval_seconds) +
      ' · waktu lokal ' + (st.local_time || '-') + ' (' + (st.timezone || state.timezone) + ')';

    setText('status-last-sample', st.last_sample_at ? formatDateTimeShort(st.last_sample_at) : 'Belum ada sampel');
    if (st.has_data && st.last_interval_seconds > 0) {
      setText('status-speed', 'Download ' + formatMbps(st.last_interval_speed.download_mbps) +
        ' · Upload ' + formatMbps(st.last_interval_speed.upload_mbps));
    } else if (st.has_data) {
      setText('status-speed', 'Menunggu interval berikutnya');
    } else {
      setText('status-speed', '-');
    }
    setText('status-reset-wrap', String(st.reset_count || 0) + ' reset · ' + String(st.wrap_count || 0) + ' wrap');
    setText('status-first', st.first_recorded_at ? formatDateTimeShort(st.first_recorded_at) : 'Belum mulai');

    var errorEl = $('collector-error');
    if (st.last_error) {
      errorEl.textContent = 'Error collector: ' + st.last_error +
        (st.last_error_at ? ' (' + formatDateTime(st.last_error_at) + ')' : '') +
        '. Dashboard tetap menampilkan data terakhir yang tersimpan.';
      errorEl.hidden = false;
    } else {
      errorEl.hidden = true;
      errorEl.textContent = '';
    }
    var note = $('status-note');
    if (stateName === 'no_data' && !st.last_error) {
      note.textContent = 'Collector belum menerima sampel pertama dari router. Periksa UPnP router dan konfigurasi URL fallback bila perlu.';
      note.hidden = false;
    } else if (stateName === 'stale') {
      note.textContent = 'Sampel terakhir lebih lama dari interval polling yang diharapkan. Collector akan mencoba lagi pada jadwal berikutnya.';
      note.hidden = false;
    } else {
      note.hidden = true;
      note.textContent = '';
    }

    var details = $('events-details');
    var list = $('events-list');
    var events = st.recent_events || [];
    list.textContent = '';
    if (events.length > 0) {
      details.hidden = false;
      events.slice(0, 6).forEach(function (ev) {
        var li = document.createElement('li');
        var when = document.createElement('span');
        when.textContent = formatDateTimeShort(ev.timestamp);
        var what = document.createElement('span');
        var label = EVENT_LABELS[ev.type] || ev.type;
        if (ev.direction) {
          label += ' (' + ev.direction + ')';
        }
        what.textContent = label + ': ' + ev.message;
        li.appendChild(when);
        li.appendChild(what);
        list.appendChild(li);
      });
    } else {
      details.hidden = true;
    }
  }

  function renderSummary() {
    var u = state.usage;
    if (!u) {
      return;
    }
    var hasData = !!u.has_data;
    var opening = u.opening || {};
    var openingKnown = !!opening.known;

    setMetric('total-value', u.total_accumulated.total, hasData);
    setSplit('total', u.total_accumulated, hasData);
    if (!hasData) {
      setText('total-foot', 'Belum ada data. Menunggu sampel pertama dari counter router.');
    } else if (openingKnown) {
      setText('total-foot', 'Termasuk saldo awal ' + formatBytes(opening.total) + ' yang dicatat ' + formatDateID(opening.recorded_date) + '.');
    } else {
      setText('total-foot', 'Total kumulatif dari counter router dan catatan lokal.');
    }

    var r = u.range;
    setText('range-tag', PRESET_LABELS[state.preset] || 'Rentang');
    var rangeHasData = r.days_recorded > 0;
    setMetric('range-value', r.total.total, rangeHasData);
    setSplit('range', rangeHasData ? r.total : { received: 0, sent: 0 }, rangeHasData);
    if (!rangeHasData) {
      setText('range-foot', formatDateID(r.start) + ' - ' + formatDateID(r.end) + ' · belum ada hari tercatat.');
    } else {
      var foot = formatDateID(r.start) + ' - ' + formatDateID(r.end) + ' · ' +
        r.days_recorded + ' hari tercatat · rata-rata ' + formatBytes(r.average_per_day.total) + '/hari';
      if (r.opening_included) {
        foot += ' · termasuk saldo awal';
      }
      setText('range-foot', foot);
    }

    var t = u.today;
    setText('today-date', formatDateID(t.start));
    var todayHasData = t.days_recorded > 0;
    setMetric('today-value', t.total.total, todayHasData);
    setSplit('today', todayHasData ? t.total : { received: 0, sent: 0 }, todayHasData);
    if (!todayHasData) {
      setText('today-foot', 'Belum ada data untuk hari ini.');
    } else if (t.opening_included) {
      setText('today-foot', 'Termasuk saldo awal ' + formatBytes(t.opening.total) + ' yang dicatat hari ini.');
    } else {
      setText('today-foot', 'Delta tercatat hari ini hingga sampel terakhir.');
    }

    var m = u.month;
    setText('month-date', formatMonthID(m.start));
    var monthHasData = m.days_recorded > 0;
    setMetric('month-value', m.total.total, monthHasData);
    setSplit('month', monthHasData ? m.total : { received: 0, sent: 0 }, monthHasData);
    if (!monthHasData) {
      setText('month-foot', 'Belum ada data pada bulan kalender ini.');
    } else if (m.opening_included) {
      setText('month-foot', 'Termasuk saldo awal ' + formatBytes(m.opening.total) + ' yang dicatat ' + formatDateID(opening.recorded_date) + ' · ' +
        m.days_recorded + ' hari tercatat.');
    } else {
      setText('month-foot', m.days_recorded + ' hari tercatat · rata-rata ' + formatBytes(m.average_per_day.total) + '/hari.');
    }
  }

  function renderOpening() {
    var u = state.usage;
    if (!u) {
      return;
    }
    var op = u.opening || {};
    var badge = $('opening-badge');
    if (op.known) {
      badge.textContent = 'Tercatat';
      badge.className = 'badge badge-info';
      setText('opening-total', formatBytes(op.total));
      setText('opening-download', formatBytes(op.received));
      setText('opening-upload', formatBytes(op.sent));
      setText('opening-date', 'Dicatat ' + formatDateTime(op.recorded_at));
      setText('opening-note', 'Saldo awal adalah nilai counter router saat pertama kali dibaca dan tidak diklaim sebagai pemakaian satu hari tertentu. Awal periode counter router tidak diketahui; saldo awal disimpan terpisah dari delta harian.');
    } else {
      badge.textContent = 'Belum tercatat';
      badge.className = 'badge badge-neutral';
      setText('opening-total', '-');
      setText('opening-download', '-');
      setText('opening-upload', '-');
      setText('opening-date', '');
      setText('opening-note', 'Menunggu sampel pertama dari router. Saldo awal akan diambil otomatis dari counter router saat sampel pertama berhasil.');
    }
  }

  function renderPeriod() {
    var u = state.usage;
    if (!u) {
      return;
    }
    var buttons = document.querySelectorAll('[data-preset]');
    for (var i = 0; i < buttons.length; i++) {
      var active = buttons[i].getAttribute('data-preset') === state.preset;
      buttons[i].classList.toggle('active', active);
    }
    var startInput = $('start-date');
    var endInput = $('end-date');
    if (document.activeElement !== startInput) {
      startInput.value = state.range.start;
    }
    if (document.activeElement !== endInput) {
      endInput.value = state.range.end;
    }
    var hourlyInput = $('hourly-date');
    if (document.activeElement !== hourlyInput) {
      hourlyInput.value = state.hourlyDate || state.today;
    }
    var r = u.range;
    if (r.days_recorded > 0) {
      setText('period-summary', formatDateID(r.start) + ' - ' + formatDateID(r.end) + ' · ' +
        r.days_recorded + ' hari tercatat dari ' + r.days_in_range + ' hari kalender · rata-rata ' +
        formatBytes(r.average_per_day.total) + '/hari.');
    } else {
      setText('period-summary', formatDateID(r.start) + ' - ' + formatDateID(r.end) + ' · belum ada data pada rentang ini.');
    }
    var noteEl = $('range-opening-note');
    if (r.opening_included && u.opening && u.opening.known) {
      noteEl.textContent = 'Rentang ini mencakup saldo awal ' + formatBytes(u.opening.total) +
        ' (download ' + formatBytes(u.opening.received) + ', upload ' + formatBytes(u.opening.sent) +
        ') yang dicatat pada ' + formatDateID(u.opening.recorded_date) + '. Total rentang sudah memasukkan saldo awal; awal periode counter router tidak diketahui.';
      noteEl.hidden = false;
    } else {
      noteEl.hidden = true;
      noteEl.textContent = '';
    }
  }

  function settingsSignature(s) {
    if (!s) {
      return '';
    }
    return [s.quota_enabled, s.quota_target_bytes, s.reset_day, s.mode].join('|');
  }

  function populateQuotaForm(force) {
    var s = state.settings;
    if (!s) {
      return;
    }
    var sig = settingsSignature(s);
    if (!force && state.formSignature === sig) {
      return;
    }
    var form = $('quota-form');
    if (!force && form.contains(document.activeElement)) {
      return;
    }
    state.formSignature = sig;
    $('quota-enabled').checked = !!s.quota_enabled;
    var gb = Number(s.quota_target_gb) || 0;
    var unit = 'GB';
    var value = gb;
    if (gb >= 1000) {
      unit = 'TB';
      value = gb / 1000;
    }
    $('quota-unit').value = unit;
    if (!gb) {
      $('quota-value').value = '';
    } else {
      $('quota-value').value = formatDecimal(Math.round(value * 1e6) / 1e6, 6).replace(',', '.');
    }
    $('quota-reset-day').value = String(s.reset_day || 1);
    $('quota-mode').value = s.mode === 'download' ? 'download' : 'total';
  }

  function renderQuotaForm(force) {
    populateQuotaForm(force);
  }

  function quotaFormMessage(text, kind) {
    var el = $('quota-form-message');
    el.textContent = text || '';
    el.className = 'form-message' + (kind ? ' ' + kind : '');
  }

  function renderQuotaDisplay() {
    var display = $('quota-display');
    var badge = $('quota-badge');
    var s = state.settings;
    var q = state.quota;
    if (!s) {
      return;
    }
    if (!s.quota_enabled) {
      badge.textContent = 'Nonaktif';
      badge.className = 'badge badge-neutral';
      display.innerHTML = '<p class="muted">Estimasi kuota nonaktif. Isi target kuota dan tanggal reset di formulir, lalu aktifkan untuk melihat pemakaian periode berjalan, sisa estimasi, dan proyeksi.</p>';
      return;
    }
    if (!q) {
      display.innerHTML = '<p class="muted">Memuat estimasi kuota...</p>';
      return;
    }
    var warning = q.warning_level || 'ok';
    var warningText = '';
    var badgeText = 'Dalam target';
    var badgeClass = 'badge-ok';
    if (warning === 'warning80') {
      badgeText = 'Di atas 80%';
      badgeClass = 'badge-warn';
      warningText = 'Pemakaian periode berjalan sudah melewati 80% dari target estimasi.';
    } else if (warning === 'warning90') {
      badgeText = 'Di atas 90%';
      badgeClass = 'badge-warn';
      warningText = 'Pemakaian periode berjalan sudah melewati 90% dari target estimasi.';
    } else if (warning === 'exceeded') {
      badgeText = 'Melewati target';
      badgeClass = 'badge-danger';
      warningText = 'Pemakaian periode berjalan sudah mencapai atau melewati target estimasi.';
    }
    badge.textContent = badgeText;
    badge.className = 'badge ' + badgeClass;
    var percentClamped = Math.max(0, Math.min(100, Number(q.percent) || 0));
    var modeLabel = q.mode === 'download' ? 'Download saja' : 'Download + upload';
    var html = '';
    html += '<div class="quota-topline">';
    html += '<span class="quota-used">' + formatBytes(q.used_bytes) + '</span>';
    html += '<span class="quota-target">terpakai dari target ' + formatBytes(q.quota_target_bytes) + ' (' + formatPercent(q.percent) + ')</span>';
    html += '</div>';
    html += '<progress class="quota-progress ' + warning + '" max="100" value="' + percentClamped + '" aria-label="Persentase estimasi kuota terpakai"></progress>';
    html += '<p class="muted small">Periode berjalan ' + formatDateID(q.period_start) + ' - ' + formatDateID(q.period_end) + ' · mode ' + modeLabel + '</p>';
    html += '<div class="quota-meta">';
    html += '<div class="quota-meta-item"><span class="label">Sisa estimasi</span><strong>' + (warning === 'exceeded' ? '0 B (target terlampaui)' : formatBytes(q.remaining_bytes)) + '</strong></div>';
    html += '<div class="quota-meta-item"><span class="label">Rata-rata harian</span><strong>' + formatBytes(q.average_per_day) + '/hari</strong></div>';
    html += '<div class="quota-meta-item"><span class="label">Proyeksi akhir periode</span><strong>' + formatBytes(q.projected_bytes) + '</strong></div>';
    html += '<div class="quota-meta-item"><span class="label">Hari tercatat</span><strong>' + q.days_recorded + ' dari ' + q.days_in_period + ' hari</strong></div>';
    html += '</div>';
    if (q.opening_included) {
      html += '<p class="muted small">Termasuk saldo awal ' + formatBytes(q.opening_bytes.total) + ' yang dicatat pada periode ini.</p>';
    }
    if (warningText) {
      html += '<div class="quota-warning ' + warning + '">' + warningText + '</div>';
    }
    html += '<p class="muted small">Estimasi lokal dari counter router, bukan sisa kuota resmi penyedia. Proyeksi dihitung dari rata-rata hari yang benar-benar tercatat.</p>';
    display.innerHTML = html;
  }

  function renderMonthlyList() {
    var container = $('monthly-list');
    container.textContent = '';
    var months = state.monthly && state.monthly.months ? state.monthly.months : [];
    var visible = months.filter(function (m) {
      return m.recorded || (m.opening_included && m.opening);
    });
    if (visible.length === 0) {
      return;
    }
    var header = document.createElement('div');
    header.className = 'month-row month-header';
    ['Bulan', 'Download', 'Upload', 'Total'].forEach(function (label) {
      var cell = document.createElement('span');
      cell.textContent = label;
      if (label !== 'Bulan') {
        cell.className = 'num';
      }
      header.appendChild(cell);
    });
    container.appendChild(header);
    visible.slice().reverse().forEach(function (m) {
      var openRx = m.opening ? m.opening.received : 0;
      var openTx = m.opening ? m.opening.sent : 0;
      var dl = m.received + openRx;
      var ul = m.sent + openTx;
      var row = document.createElement('div');
      row.className = 'month-row';
      var name = document.createElement('span');
      name.className = 'month-name';
      name.textContent = formatMonthLongID(m.month);
      if (m.opening_included) {
        var sub = document.createElement('span');
        sub.className = 'sub';
        sub.textContent = 'termasuk saldo awal ' + formatBytes(m.opening.total);
        name.appendChild(sub);
      }
      row.appendChild(name);
      [dl, ul, m.total_including_opening].forEach(function (val) {
        var cell = document.createElement('span');
        cell.className = 'num';
        cell.textContent = formatBytes(val);
        row.appendChild(cell);
      });
      container.appendChild(row);
    });
  }

  function renderFooter() {
    setText('tz-label', state.timezone);
    setText('footer-tz', state.timezone);
    if (state.status) {
      setText('footer-updated', 'Terakhir diperbarui ' + formatDateTime(state.status.now) +
        ' · sampel terakhir ' + (state.status.last_sample_at ? formatDateTime(state.status.last_sample_at) : 'belum ada') + '.');
    }
  }

  function updateExportLink() {
    var link = $('export-link');
    if (!link) {
      return;
    }
    if (state.range.start && state.range.end) {
      link.href = '/api/export.csv?start=' + encodeURIComponent(state.range.start) + '&end=' + encodeURIComponent(state.range.end);
      link.setAttribute('download', 'wanmeter-' + state.range.start + '-' + state.range.end + '.csv');
    }
  }

  // ---------- Charts ----------

  function fitCanvas(canvas) {
    var parent = canvas.parentElement;
    var cssW = Math.max(220, parent.clientWidth || 300);
    var cssH = canvas.clientHeight || 240;
    var dpr = Math.min(window.devicePixelRatio || 1, 2);
    canvas.width = Math.round(cssW * dpr);
    canvas.height = Math.round(cssH * dpr);
    var ctx = canvas.getContext('2d');
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    return { ctx: ctx, w: cssW, h: cssH };
  }

  function setupTooltip(canvasId, tooltipId, redraw) {
    var canvas = $(canvasId);
    var tooltip = $(tooltipId);
    if (!canvas || !tooltip) {
      return;
    }
    canvas.addEventListener('mousemove', function (ev) {
      var layout = canvas._layout;
      if (!layout) {
        return;
      }
      var rect = canvas.getBoundingClientRect();
      var x = ev.clientX - rect.left;
      var y = ev.clientY - rect.top;
      var idx = Math.floor((x - layout.pad.left) / layout.slot);
      if (idx < 0 || idx >= layout.items.length) {
        tooltip.hidden = true;
        if (canvas._hover !== -1) {
          canvas._hover = -1;
          redraw();
        }
        return;
      }
      var item = layout.items[idx];
      if (!item) {
        tooltip.hidden = true;
        return;
      }
      tooltip.innerHTML = layout.tooltip(item);
      tooltip.hidden = false;
      var wrap = canvas.parentElement.getBoundingClientRect();
      var left = ev.clientX - wrap.left + 12;
      var top = ev.clientY - wrap.top + 12;
      var maxLeft = canvas.parentElement.clientWidth - tooltip.offsetWidth - 4;
      var maxTop = canvas.parentElement.clientHeight - tooltip.offsetHeight - 4;
      if (left > maxLeft) {
        left = Math.max(4, ev.clientX - wrap.left - tooltip.offsetWidth - 12);
      }
      if (top > maxTop) {
        top = Math.max(4, ev.clientY - wrap.top - tooltip.offsetHeight - 12);
      }
      tooltip.style.left = Math.max(4, left) + 'px';
      tooltip.style.top = Math.max(4, top) + 'px';
      if (canvas._hover !== idx) {
        canvas._hover = idx;
        redraw();
      }
    });
    canvas.addEventListener('mouseleave', function () {
      tooltip.hidden = true;
      if (canvas._hover !== -1) {
        canvas._hover = -1;
        redraw();
      }
    });
  }

  function drawStackedBars(canvasId, items, options) {
    var canvas = $(canvasId);
    if (!canvas) {
      return;
    }
    options = options || {};
    var fit = fitCanvas(canvas);
    var ctx = fit.ctx;
    var w = fit.w;
    var h = fit.h;
    ctx.clearRect(0, 0, w, h);
    if (!items || items.length === 0) {
      canvas._layout = null;
      return;
    }
    var font = (w < 420 ? 10 : 11) + 'px ' + 'system-ui, -apple-system, "Segoe UI", Roboto, Arial, sans-serif';
    ctx.font = font;
    ctx.lineWidth = 1;
    var maxVal = 0;
    items.forEach(function (it) {
      var total = (it.dl || 0) + (it.ul || 0);
      if (total > maxVal) {
        maxVal = total;
      }
    });
    if (maxVal <= 0) {
      maxVal = 1;
    }
    var maxLabelW = 0;
    for (var m = 0; m <= 4; m++) {
      var lw = ctx.measureText(formatBytes(maxVal * m / 4)).width;
      if (lw > maxLabelW) {
        maxLabelW = lw;
      }
    }
    var leftPad = Math.max(44, Math.ceil(maxLabelW) + 12);
    leftPad = Math.min(leftPad, Math.floor(w * 0.38));
    var pad = { left: leftPad, right: 8, top: 12, bottom: 24 };
    var plotW = Math.max(10, w - pad.left - pad.right);
    var plotH = Math.max(10, h - pad.top - pad.bottom);
    var slot = plotW / items.length;
    var axisColor = '#dfe6ef';
    var textColor = '#6b7a90';
    // Horizontal grid + y labels.
    for (var g = 0; g <= 4; g++) {
      var gy = pad.top + plotH * (1 - g / 4);
      ctx.strokeStyle = axisColor;
      ctx.beginPath();
      ctx.moveTo(pad.left, Math.round(gy) + 0.5);
      ctx.lineTo(w - pad.right, Math.round(gy) + 0.5);
      ctx.stroke();
      ctx.fillStyle = textColor;
      ctx.textAlign = 'right';
      ctx.textBaseline = 'middle';
      ctx.fillText(formatBytes(maxVal * g / 4), pad.left - 6, gy);
    }
    // Bars.
    var maxBar = items.length <= 3 ? 48 : 26;
    var barW = Math.max(1, Math.min(maxBar, slot * 0.68));
    items.forEach(function (it, i) {
      var cx = pad.left + slot * (i + 0.5);
      var x = cx - barW / 2;
      var dl = it.dl || 0;
      var ul = it.ul || 0;
      var dlH = dl > 0 ? Math.max(1, dl / maxVal * plotH) : 0;
      var ulH = ul > 0 ? Math.max(1, ul / maxVal * plotH) : 0;
      if (canvas._hover === i) {
        ctx.fillStyle = 'rgba(37, 99, 235, 0.07)';
        ctx.fillRect(pad.left + slot * i, pad.top, slot, plotH);
      }
      if (dl > 0) {
        ctx.fillStyle = '#2563eb';
        ctx.fillRect(x, pad.top + plotH - dlH, barW, dlH);
      }
      if (ul > 0) {
        ctx.fillStyle = '#0f766e';
        var ulBottom = pad.top + plotH - dlH;
        ctx.fillRect(x, ulBottom - ulH, barW, ulH);
      }
      if (dl <= 0 && ul <= 0 && it.recorded) {
        ctx.fillStyle = '#94a3b8';
        ctx.fillRect(x, pad.top + plotH - 2, barW, 2);
      }
    });
    // Baseline.
    ctx.strokeStyle = '#c5d0de';
    ctx.beginPath();
    ctx.moveTo(pad.left, pad.top + plotH + 0.5);
    ctx.lineTo(w - pad.right, pad.top + plotH + 0.5);
    ctx.stroke();
    // X labels.
    var maxLabels = Math.max(2, Math.floor(plotW / (w < 420 ? 48 : 60)));
    var step = options.labelStep || Math.max(1, Math.ceil(items.length / maxLabels));
    ctx.fillStyle = textColor;
    ctx.textAlign = 'center';
    ctx.textBaseline = 'top';
    items.forEach(function (it, i) {
      if (options.labelStep) {
        if (i % step !== 0) {
          return;
        }
      } else if (i % step !== 0 && i !== items.length - 1) {
        return;
      } else if (i !== items.length - 1 && (items.length - 1 - i) < step / 2) {
        return;
      }
      if (it.label) {
        ctx.fillText(it.label, pad.left + slot * (i + 0.5), pad.top + plotH + 7);
      }
    });
    canvas._layout = {
      pad: pad,
      slot: slot,
      items: items,
      tooltip: options.tooltip || function (item) { return '<strong>' + item.label + '</strong>'; }
    };
  }

  function dailyItemTooltip(day) {
    var html = '<strong>' + formatDateID(day.date) + '</strong>';
    if (!day.recorded) {
      return html + '<div class="tip-muted">Belum ada data</div>';
    }
    html += '<div class="tip-row"><span class="tip-muted">Download</span><span>' + formatBytes(day.received) + '</span></div>';
    html += '<div class="tip-row"><span class="tip-muted">Upload</span><span>' + formatBytes(day.sent) + '</span></div>';
    html += '<div class="tip-row"><span class="tip-muted">Total harian</span><span>' + formatBytes(day.total) + '</span></div>';
    if (day.opening) {
      html += '<div class="tip-row"><span class="tip-muted">Saldo awal</span><span>' + formatBytes(day.opening.total) + '</span></div>';
    }
    return html;
  }

  function hourlyItemTooltip(date, hour) {
    var html = '<strong>' + formatDateID(date) + ' · ' + hour.label + '</strong>';
    if (!hour.recorded) {
      return html + '<div class="tip-muted">Belum ada data</div>';
    }
    html += '<div class="tip-row"><span class="tip-muted">Download</span><span>' + formatBytes(hour.received) + '</span></div>';
    html += '<div class="tip-row"><span class="tip-muted">Upload</span><span>' + formatBytes(hour.sent) + '</span></div>';
    html += '<div class="tip-row"><span class="tip-muted">Total</span><span>' + formatBytes(hour.total) + '</span></div>';
    return html;
  }

  function monthlyItemTooltip(m) {
    var open = m.opening || null;
    var dl = m.received + (open ? open.received : 0);
    var ul = m.sent + (open ? open.sent : 0);
    var html = '<strong>' + formatMonthLongID(m.month) + '</strong>';
    if (!m.recorded) {
      return html + '<div class="tip-muted">Belum ada data</div>';
    }
    html += '<div class="tip-row"><span class="tip-muted">Download</span><span>' + formatBytes(dl) + '</span></div>';
    html += '<div class="tip-row"><span class="tip-muted">Upload</span><span>' + formatBytes(ul) + '</span></div>';
    html += '<div class="tip-row"><span class="tip-muted">Total bulan</span><span>' + formatBytes(m.total_including_opening) + '</span></div>';
    if (open) {
      html += '<div class="tip-row"><span class="tip-muted">Saldo awal</span><span>' + formatBytes(open.total) + '</span></div>';
    }
    return html;
  }

  function renderDailyChart() {
    var canvas = $('daily-chart');
    var empty = $('daily-empty');
    var data = state.daily;
    var subtitle = $('daily-chart-subtitle');
    if (!data) {
      return;
    }
    var recordedDays = (data.days || []).filter(function (d) { return d.recorded; }).length;
    subtitle.textContent = formatDateID(data.start) + ' - ' + formatDateID(data.end) + ' · ' +
      recordedDays + ' hari tercatat' + (data.days && data.days.length > 1 ? ' · grafik memakai delta harian' : '');
    if (recordedDays === 0) {
      empty.hidden = false;
      empty.textContent = 'Belum ada data pada rentang ini.';
      canvas._layout = null;
      var fit = fitCanvas(canvas);
      fit.ctx.clearRect(0, 0, fit.w, fit.h);
      return;
    }
    empty.hidden = true;
    var items = (data.days || []).map(function (d) {
      return {
        date: d.date,
        label: d.date.slice(8, 10) + '/' + d.date.slice(5, 7),
        dl: d.recorded ? d.received : 0,
        ul: d.recorded ? d.sent : 0,
        recorded: d.recorded,
        raw: d
      };
    });
    drawStackedBars('daily-chart', items, {
      tooltip: function (item) {
        return dailyItemTooltip(item.raw);
      }
    });
  }

  function renderHourlyChart() {
    var canvas = $('hourly-chart');
    var empty = $('hourly-empty');
    var note = $('hourly-opening-note');
    var data = state.hourly;
    var subtitle = $('hourly-chart-subtitle');
    if (!data) {
      return;
    }
    var recorded = (data.hours || []).filter(function (h) { return h.recorded; }).length;
    subtitle.textContent = formatDateID(data.date) + ' · ' + recorded + ' jam tercatat';
    if (note) {
      if (data.opening) {
        note.textContent = 'Tanggal ini mencatat saldo awal ' + formatBytes(data.opening.total) +
          '. Saldo awal ditampilkan terpisah dan tidak dimasukkan ke grafik per jam.';
        note.hidden = false;
      } else {
        note.hidden = true;
        note.textContent = '';
      }
    }
    if (recorded === 0) {
      empty.hidden = false;
      empty.textContent = 'Belum ada data per jam untuk tanggal ini.';
      canvas._layout = null;
      var fit = fitCanvas(canvas);
      fit.ctx.clearRect(0, 0, fit.w, fit.h);
      return;
    }
    empty.hidden = true;
    var items = data.hours.map(function (h) {
      return {
        label: pad2(h.hour),
        dl: h.recorded ? h.received : 0,
        ul: h.recorded ? h.sent : 0,
        recorded: h.recorded,
        raw: h
      };
    });
    drawStackedBars('hourly-chart', items, {
      labelStep: 3,
      tooltip: function (item) {
        return hourlyItemTooltip(data.date, item.raw);
      }
    });
  }

  function renderMonthlyChart() {
    var canvas = $('monthly-chart');
    var empty = $('monthly-empty');
    var data = state.monthly;
    if (!data) {
      return;
    }
    var months = data.months || [];
    var visible = months.filter(function (m) {
      return m.recorded;
    });
    if (visible.length === 0) {
      empty.hidden = false;
      empty.textContent = 'Belum ada data bulanan.';
      canvas._layout = null;
      var fit = fitCanvas(canvas);
      fit.ctx.clearRect(0, 0, fit.w, fit.h);
      return;
    }
    empty.hidden = true;
    var items = visible.map(function (m) {
      var open = m.opening || null;
      return {
        label: formatMonthID(m.month),
        dl: m.received + (open ? open.received : 0),
        ul: m.sent + (open ? open.sent : 0),
        recorded: m.recorded,
        raw: m
      };
    });
    drawStackedBars('monthly-chart', items, {
      tooltip: function (item) {
        return monthlyItemTooltip(item.raw);
      }
    });
  }

  function renderCharts() {
    renderDailyChart();
    renderHourlyChart();
    renderMonthlyChart();
  }

  function handlePreset(preset) {
    state.preset = preset;
    state.range = computePresetRange(preset, state.today);
    if (preset === 'today') {
      state.hourlyDate = state.today;
    }
    $('start-date').value = state.range.start;
    $('end-date').value = state.range.end;
    if (preset === 'today') {
      $('hourly-date').value = state.hourlyDate;
    }
    loadRange().catch(showGlobalError);
  }

  async function handleRangeSubmit(ev) {
    ev.preventDefault();
    var start = $('start-date').value;
    var end = $('end-date').value;
    if (!start || !end) {
      showToast('Isi tanggal mulai dan selesai.');
      return;
    }
    if (start > end) {
      showToast('Tanggal selesai tidak boleh sebelum tanggal mulai.');
      return;
    }
    state.range = { start: start, end: end };
    state.preset = 'custom';
    if (start === end) {
      state.hourlyDate = start;
      $('hourly-date').value = start;
    }
    try {
      await loadRange();
    } catch (e) {
      showGlobalError(e);
    }
  }

  async function handleHourlyDateChange() {
    var val = $('hourly-date').value;
    if (!val) {
      return;
    }
    state.hourlyDate = val;
    try {
      await loadHourly();
    } catch (e) {
      showGlobalError(e);
    }
  }

  async function handleQuotaSubmit(ev) {
    ev.preventDefault();
    if (state.savingQuota) {
      return;
    }
    var enabled = $('quota-enabled').checked;
    var rawValue = $('quota-value').value.trim();
    var unit = $('quota-unit').value;
    var resetDay = Number($('quota-reset-day').value);
    var mode = $('quota-mode').value;
    if (!isFinite(resetDay) || resetDay < 1 || resetDay > 28 || Math.floor(resetDay) !== resetDay) {
      quotaFormMessage('Tanggal reset harus bilangan bulat 1 sampai 28.', 'error');
      return;
    }
    var value = rawValue === '' ? 0 : Number(rawValue);
    if (!isFinite(value) || value < 0) {
      quotaFormMessage('Target kuota harus berupa angka tidak negatif.', 'error');
      return;
    }
    if (enabled && value <= 0) {
      quotaFormMessage('Isi target kuota lebih dari 0 untuk mengaktifkan estimasi.', 'error');
      return;
    }
    var gb = unit === 'TB' ? value * 1000 : value;
    if (gb > 1000000) {
      quotaFormMessage('Target kuota terlalu besar.', 'error');
      return;
    }
    state.savingQuota = true;
    quotaFormMessage('Menyimpan pengaturan...', '');
    try {
      var saved = await api('/api/settings', {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          quota_enabled: enabled,
          quota_target_gb: gb,
          reset_day: resetDay,
          mode: mode
        })
      });
      state.settings = saved;
      state.quota = await api('/api/quota');
      state.formSignature = '';
      renderQuotaForm(true);
      renderQuotaDisplay();
      quotaFormMessage('Pengaturan tersimpan.', 'ok');
      showToast('Pengaturan estimasi kuota tersimpan.');
      try {
        var st = await api('/api/status');
        state.status = st;
        renderStatus();
      } catch (e2) {
        // status will refresh on next cycle
      }
    } catch (e) {
      quotaFormMessage(e.message || 'Gagal menyimpan pengaturan.', 'error');
    } finally {
      state.savingQuota = false;
    }
  }

  function setupEvents() {
    var presetButtons = document.querySelectorAll('[data-preset]');
    for (var i = 0; i < presetButtons.length; i++) {
      presetButtons[i].addEventListener('click', function () {
        handlePreset(this.getAttribute('data-preset'));
      });
    }
    $('range-form').addEventListener('submit', handleRangeSubmit);
    $('hourly-date').addEventListener('change', handleHourlyDateChange);
    $('quota-form').addEventListener('submit', handleQuotaSubmit);

    var resizeTimer = null;
    window.addEventListener('resize', function () {
      clearTimeout(resizeTimer);
      resizeTimer = setTimeout(function () {
        renderCharts();
      }, 120);
    });

    setupTooltip('daily-chart', 'daily-tooltip', renderDailyChart);
    setupTooltip('hourly-chart', 'hourly-tooltip', renderHourlyChart);
    setupTooltip('monthly-chart', 'monthly-tooltip', renderMonthlyChart);
  }

  async function init() {
    setupEvents();
    try {
      await refreshAll(true);
    } catch (e) {
      showGlobalError(e);
      state.refreshTimer = setTimeout(async function retry() {
        try {
          await refreshAll(true);
        } catch (err) {
          showGlobalError(err);
          state.refreshTimer = setTimeout(retry, 15000);
        }
      }, 15000);
    }
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', init);
  } else {
    init();
  }
})();
