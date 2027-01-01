(function () {
  'use strict';

  var I18N = {
    id: {
      appTitle: 'Penggunaan Internet Rumah',
      navAria: 'Navigasi bagian',
      navOverview: 'Ringkasan',
      navStatus: 'Status',
      navCharts: 'Grafik',
      navMonthly: 'Bulanan',
      navQuota: 'Kuota',
      navExport: 'Ekspor',
      prefsTitle: 'Preferensi',
      prefLanguage: 'Bahasa',
      langID: 'Bahasa Indonesia',
      langEN: 'English',
      prefTheme: 'Tema',
      themeAuto: 'Otomatis (sistem)',
      themeLight: 'Terang',
      themeDark: 'Gelap',
      prefCollectorInterval: 'Interval collector',
      poll10: '10 detik',
      poll30: '30 detik',
      poll60: '1 menit',
      pollIntervalSaved: 'Interval collector diubah ke {interval}.',
      pollIntervalError: 'Gagal mengubah interval collector.',
      subtitleText: 'Counter WAN router via UPnP read-only',
      timezoneWord: 'zona waktu',
      statusPillLoading: 'Memuat status...',
      statusTitle: 'Status Collector',
      statusSubtitleLoading: 'Menunggu data collector...',
      statusBadgeLoading: 'Memuat',
      statusLastSample: 'Sampel terakhir',
      statusSpeed: 'Kecepatan interval terakhir',
      statusResetWrap: 'Reset / wrap counter',
      statusFirst: 'Mulai pencatatan',
      statusToggleShow: 'Tampilkan detail status',
      statusToggleHide: 'Sembunyikan detail status',
      eventsSummary: 'Event collector terakhir',
      summaryAria: 'Ringkasan pemakaian',
      metricTotalTitle: 'Total Terakumulasi',
      metricSince: 'sejak pencatatan',
      metricDownload: 'Download',
      metricUpload: 'Upload',
      metricRangeTitle: 'Rentang Terpilih',
      metricTodayTitle: 'Hari Ini',
      metricMonthTitle: 'Bulan Ini',
      openingTitle: 'Saldo Awal Counter Router',
      openingDesc: 'Nilai counter router saat pertama dicatat, terpisah dari delta harian.',
      openingBadgeMissing: 'Belum tercatat',
      openingBadgeRecorded: 'Tercatat',
      openingTotalLabel: 'Saldo awal total',
      openingDateRecorded: 'Dicatat {time}',
      openingNoteWaiting: 'Menunggu sampel pertama dari router.',
      openingNoteRecorded: 'Awal periode counter router tidak diketahui.',
      periodTitle: 'Rentang Pemakaian',
      periodSummaryDefault: 'Pilih preset atau tanggal mulai dan selesai.',
      presetAria: 'Preset rentang tanggal',
      presetToday: 'Hari ini',
      preset7d: '7 hari',
      preset30d: '30 hari',
      presetMonth: 'Bulan ini',
      presetLastMonth: 'Bulan lalu',
      presetCustom: 'Rentang bebas',
      rangeStartLabel: 'Tanggal mulai',
      rangeEndLabel: 'Tanggal selesai',
      applyRangeButton: 'Terapkan',
      dailyTitle: 'Pemakaian Harian',
      dailySubtitleDefault: 'Delta harian pada rentang terpilih',
      dailyLegendAria: 'Legenda grafik harian',
      dailyChartAria: 'Grafik pemakaian harian download dan upload',
      dailyEmpty: 'Belum ada data pada rentang ini.',
      hourlyTitle: 'Pemakaian Per Jam',
      hourlySubtitleDefault: 'Delta per jam pada tanggal terpilih',
      hourlyLegendAria: 'Legenda grafik per jam',
      hourlyChartAria: 'Grafik pemakaian per jam download dan upload',
      hourlyEmpty: 'Belum ada data per jam untuk tanggal ini.',
      dateLabel: 'Tanggal',
      monthlyTitle: 'Pemakaian Bulanan',
      monthlyDesc: 'Ringkasan per bulan kalender, termasuk saldo awal pada bulan pencatatannya.',
      monthlyLegendAria: 'Legenda grafik bulanan',
      monthlyChartAria: 'Grafik pemakaian bulanan download dan upload',
      monthlyEmpty: 'Belum ada data bulanan.',
      monthlyListAria: 'Tabel ringkasan bulanan',
      quotaTitle: 'Estimasi Kuota / FUP Manual',
      quotaDesc: 'Estimasi lokal, bukan sisa kuota resmi penyedia.',
      quotaBadgeOff: 'Nonaktif',
      quotaBadgeInTarget: 'Dalam target',
      quotaBadge80: 'Di atas 80%',
      quotaBadge90: 'Di atas 90%',
      quotaBadgeExceeded: 'Melewati target',
      quotaDisabledText: 'Aktifkan estimasi kuota lewat formulir.',
      quotaLoading: 'Memuat estimasi kuota...',
      quotaFormEnabled: 'Tampilkan estimasi kuota',
      quotaTargetLabel: 'Target kuota',
      quotaPlaceholder: 'misalnya 500',
      quotaUnitAria: 'Satuan target kuota',
      quotaResetLabel: 'Tanggal reset bulanan',
      quotaResetHint: '1–28 agar aman di semua bulan.',
      quotaModeLabel: 'Mode hitung',
      modeTotal: 'Download + upload',
      modeDownload: 'Download saja',
      quotaSaveButton: 'Simpan pengaturan',
      quotaUsedOf: 'terpakai dari target {target} ({percent})',
      quotaPeriodMode: 'Periode {start} – {end} · mode {mode}',
      quotaRemaining: 'Sisa estimasi',
      quotaRemainingExceeded: '0 B (target terlampaui)',
      quotaAverage: 'Rata-rata harian',
      quotaAverageValue: '{avg}/hari',
      quotaProjected: 'Proyeksi akhir periode',
      quotaDaysRecorded: 'Hari tercatat',
      quotaDaysRecordedValue: '{days} dari {total} hari',
      quotaOpeningIncluded: 'Termasuk saldo awal {total} pada periode ini.',
      quotaWarning80: 'Pemakaian sudah melewati 80% target estimasi.',
      quotaWarning90: 'Pemakaian sudah melewati 90% target estimasi.',
      quotaWarningExceeded: 'Pemakaian sudah mencapai atau melewati target estimasi.',
      quotaLocalNote: 'Estimasi lokal dari counter router.',
      quotaFormSaving: 'Menyimpan pengaturan...',
      quotaFormSaved: 'Pengaturan tersimpan.',
      quotaFormErrorReset: 'Tanggal reset harus 1 sampai 28.',
      quotaFormErrorTargetNegative: 'Target kuota harus angka tidak negatif.',
      quotaFormErrorTargetZero: 'Isi target kuota lebih dari 0 untuk mengaktifkan estimasi.',
      quotaFormErrorTargetLarge: 'Target kuota terlalu besar.',
      quotaFormErrorSave: 'Gagal menyimpan pengaturan.',
      toastSaved: 'Pengaturan estimasi kuota tersimpan.',
      toastRangeRequired: 'Isi tanggal mulai dan selesai.',
      toastRangeOrder: 'Tanggal selesai tidak boleh sebelum tanggal mulai.',
      exportTitle: 'Ekspor Data Harian',
      exportDesc: 'CSV harian berisi byte mentah untuk rentang terpilih.',
      exportButton: 'Unduh CSV',
      footerNotePrefix: 'Data disimpan lokal di SQLite. Tanpa telemetry atau aset eksternal. Zona waktu ',
      footerUpdatedDefault: 'Belum ada pembaruan.',
      footerUpdatedAt: 'Terakhir diperbarui {time} · sampel terakhir {sample}.',
      footerSampleNone: 'belum ada',
      helpButtonAria: 'Bantuan dan penjelasan',
      helpClose: 'Tutup bantuan',
      helpTitle: 'Bantuan & Penjelasan',
      helpIntro: 'Ringkasan cara WanMeter membaca dan menghitung pemakaian internet rumah.',
      helpSectionCountingTitle: 'Cara perhitungan',
      helpSectionCountingText: 'Sampel pertama menjadi saldo awal dari counter router. Total adalah baseline periode sebelumnya ditambah counter saat ini. Kenaikan counter dicatat sebagai delta harian dan per jam. Saat counter turun karena reset router, counter terakhir dipindahkan ke baseline sehingga total dan laporan bulanan tidak mengulang dari nol. Wrap 32-bit dihitung melewati batas 2^32.',
      helpSectionOpeningTitle: 'Saldo awal',
      helpSectionOpeningText: 'Saldo awal adalah nilai counter router saat pertama kali dibaca dan tidak diklaim sebagai pemakaian satu hari tertentu karena awal periode counter router tidak diketahui. Saldo awal ditampilkan terpisah, dimasukkan sekali pada rentang atau bulan yang memuat tanggal pencatatannya, dan tidak digandakan pada rentang setelahnya.',
      helpSectionQuotaTitle: 'Estimasi kuota / FUP',
      helpSectionQuotaText: 'Perhitungan kuota bersifat lokal dari counter router, bukan sisa kuota resmi penyedia. Periode dimulai pada tanggal reset yang dipilih (1–28). Mode download saja atau download + upload dapat dipilih. Rata-rata dan proyeksi dihitung dari hari yang benar-benar tercatat. Ambang peringatan visual adalah 80%, 90%, dan 100%.',
      helpSectionDataTitle: 'Data dan waktu',
      helpSectionDataText: 'Data disimpan persisten di SQLite lokal dan tetap ada setelah STB atau router reboot. Tanggal harian mengikuti zona waktu yang dikonfigurasi (default Asia/Jakarta). Delta diatribusikan ke waktu sampel diterima sehingga batas hari bisa meleset maksimal sekitar interval polling. Agregasi harian dan bulanan disimpan permanen; bucket per jam dan event collector mengikuti masa retensi (default 90 hari). Hari tanpa sampel ditampilkan sebagai belum ada data, bukan 0 B.',
      helpSectionSecurityTitle: 'UPnP dan keamanan',
      helpSectionSecurityText: 'WanMeter hanya membaca GetTotalBytesReceived dan GetTotalBytesSent; aplikasi tidak pernah membuat atau menghapus port forwarding maupun mengubah konfigurasi router. Dashboard ditujukan untuk LAN tepercaya. Aktifkan autentikasi token/Basic sebelum mengakses dari luar LAN melalui VPN, Tailscale, atau Cloudflare Tunnel + Access; jangan melakukan port forwarding langsung ke dashboard.',
      helpSectionLimitsTitle: 'Keterbatasan akurasi',
      helpSectionLimitsText: 'Counter router dapat berbeda dari accounting penyedia karena overhead PPPoE/Ethernet, retransmisi, dan metode pencatatan penyedia. Sebagian router memakai counter 32-bit atau 64-bit dengan akurasi berbeda. Jika STB dan router mati bersamaan, sebagian kecil trafik di sekitar restart dapat hilang atau tercatat dari counter awal router. Data per perangkat tidak tersedia dari counter WAN.',
      statusOk: 'Collector sehat',
      statusError: 'Collector error',
      statusStale: 'Data collector basi',
      statusNoData: 'Menunggu sampel pertama',
      pollingSummary: 'Polling router {poll} · {time} ({tz})',
      noSampleYet: 'Belum ada sampel',
      speedLabel: 'Download {down} · Upload {up}',
      waitingInterval: 'Menunggu interval berikutnya',
      resetWrapValue: '{reset} reset · {wrap} wrap',
      notStartedYet: 'Belum mulai',
      collectorErrorText: 'Error collector: {message}{at}. Data terakhir tetap ditampilkan.',
      atTime: ' pada {time}',
      statusNoteNoData: 'Belum ada sampel dari router. Periksa UPnP router atau URL fallback.',
      statusNoteStale: 'Sampel terakhir lebih lama dari interval polling.',
      eventOpening: 'Saldo awal',
      eventReset: 'Reset',
      eventWrap: 'Wrap',
      eventError: 'Error',
      eventRecovery: 'Pulih',
      noDataYet: 'Belum ada data',
      totalFootNoData: 'Belum ada data. Menunggu sampel pertama.',
      totalFootOpening: 'Termasuk saldo awal {total} ({date}).',
      totalFootDefault: 'Total kumulatif counter router dan catatan lokal.',
      rangeFootNoData: '{start} – {end} · belum ada data.',
      rangeFoot: '{start} – {end} · {days} hari tercatat · rata-rata {avg}/hari{suffix}',
      includingOpeningSuffix: ' · termasuk saldo awal',
      todayFootNoData: 'Belum ada data untuk hari ini.',
      todayFootOpening: 'Termasuk saldo awal {total} yang dicatat hari ini.',
      todayFootDefault: 'Delta hari ini hingga sampel terakhir.',
      monthFootNoData: 'Belum ada data bulan ini.',
      monthFootOpening: 'Termasuk saldo awal {total} ({date}) · {days} hari tercatat.',
      monthFootDefault: '{days} hari tercatat · rata-rata {avg}/hari.',
      periodSummaryNoData: '{start} – {end} · belum ada data pada rentang ini.',
      periodSummary: '{start} – {end} · {days} dari {rangeDays} hari tercatat · rata-rata {avg}/hari.',
      rangeOpeningNotice: 'Rentang ini mencakup saldo awal {total} (download {dl}, upload {ul}) yang dicatat {date}.',
      dailySubtitle: '{start} – {end} · {days} hari tercatat{suffix}',
      dailyDeltaSuffix: ' · grafik memakai delta harian',
      hourlySubtitle: '{date} · {hours} jam tercatat',
      hourlyOpeningNote: 'Tanggal ini memuat saldo awal {total}; tidak dimasukkan ke grafik per jam.',
      tooltipNoData: 'Belum ada data',
      tooltipDailyTotal: 'Total harian',
      tooltipOpening: 'Saldo awal',
      tooltipTotal: 'Total',
      tooltipMonthlyTotal: 'Total bulanan',
      monthHeaderMonth: 'Bulan',
      totalLabel: 'Total',
      monthlyOpeningSub: 'termasuk saldo awal {total}',
      durationSec: '{value} detik',
      durationMin: '{value} menit',
      durationHour: '{value} jam',
      globalError: 'Gagal memuat data: {msg}. Data terakhir tetap ditampilkan.',
      authError: 'Autentikasi diperlukan. Muat ulang halaman dan masukkan token/kredensial yang benar.',
      connectionError: 'tidak dapat terhubung ke server WanMeter'
    },
    en: {
      appTitle: 'Home Internet Usage',
      navAria: 'Section navigation',
      navOverview: 'Overview',
      navStatus: 'Status',
      navCharts: 'Charts',
      navMonthly: 'Monthly',
      navQuota: 'Quota',
      navExport: 'Export',
      prefsTitle: 'Preferences',
      prefLanguage: 'Language',
      langID: 'Bahasa Indonesia',
      langEN: 'English',
      prefTheme: 'Theme',
      themeAuto: 'Auto (system)',
      themeLight: 'Light',
      themeDark: 'Dark',
      prefCollectorInterval: 'Collector interval',
      poll10: '10 seconds',
      poll30: '30 seconds',
      poll60: '1 minute',
      pollIntervalSaved: 'Collector interval changed to {interval}.',
      pollIntervalError: 'Failed to change collector interval.',
      subtitleText: 'Router WAN counter via read-only UPnP',
      timezoneWord: 'timezone',
      statusPillLoading: 'Loading status...',
      statusTitle: 'Collector Status',
      statusSubtitleLoading: 'Waiting for collector data...',
      statusBadgeLoading: 'Loading',
      statusLastSample: 'Last sample',
      statusSpeed: 'Last interval speed',
      statusResetWrap: 'Counter resets / wraps',
      statusFirst: 'Recording since',
      statusToggleShow: 'Show status details',
      statusToggleHide: 'Hide status details',
      eventsSummary: 'Recent collector events',
      summaryAria: 'Usage summary',
      metricTotalTitle: 'Total Accumulated',
      metricSince: 'since recording started',
      metricDownload: 'Download',
      metricUpload: 'Upload',
      metricRangeTitle: 'Selected Range',
      metricTodayTitle: 'Today',
      metricMonthTitle: 'This Month',
      openingTitle: 'Router Counter Opening Balance',
      openingDesc: 'Router counter value at first reading, kept separate from daily deltas.',
      openingBadgeMissing: 'Not recorded',
      openingBadgeRecorded: 'Recorded',
      openingTotalLabel: 'Opening balance total',
      openingDateRecorded: 'Recorded {time}',
      openingNoteWaiting: 'Waiting for the first sample from the router.',
      openingNoteRecorded: 'The start of the router counter period is unknown.',
      periodTitle: 'Usage Range',
      periodSummaryDefault: 'Choose a preset or start and end dates.',
      presetAria: 'Date range presets',
      presetToday: 'Today',
      preset7d: '7 days',
      preset30d: '30 days',
      presetMonth: 'This month',
      presetLastMonth: 'Last month',
      presetCustom: 'Custom range',
      rangeStartLabel: 'Start date',
      rangeEndLabel: 'End date',
      applyRangeButton: 'Apply',
      dailyTitle: 'Daily Usage',
      dailySubtitleDefault: 'Daily delta for the selected range',
      dailyLegendAria: 'Daily chart legend',
      dailyChartAria: 'Daily download and upload usage chart',
      dailyEmpty: 'No data yet for this range.',
      hourlyTitle: 'Hourly Usage',
      hourlySubtitleDefault: 'Hourly delta for the selected date',
      hourlyLegendAria: 'Hourly chart legend',
      hourlyChartAria: 'Hourly download and upload usage chart',
      hourlyEmpty: 'No hourly data yet for this date.',
      dateLabel: 'Date',
      monthlyTitle: 'Monthly Usage',
      monthlyDesc: 'Calendar month summary, including opening balance in its recorded month.',
      monthlyLegendAria: 'Monthly chart legend',
      monthlyChartAria: 'Monthly download and upload usage chart',
      monthlyEmpty: 'No monthly data yet.',
      monthlyListAria: 'Monthly summary table',
      quotaTitle: 'Manual Quota / FUP Estimate',
      quotaDesc: 'Local estimate, not the provider official remaining quota.',
      quotaBadgeOff: 'Disabled',
      quotaBadgeInTarget: 'Within target',
      quotaBadge80: 'Above 80%',
      quotaBadge90: 'Above 90%',
      quotaBadgeExceeded: 'Over target',
      quotaDisabledText: 'Enable the quota estimate in the form.',
      quotaLoading: 'Loading quota estimate...',
      quotaFormEnabled: 'Show quota estimate',
      quotaTargetLabel: 'Quota target',
      quotaPlaceholder: 'e.g. 500',
      quotaUnitAria: 'Quota target unit',
      quotaResetLabel: 'Monthly reset day',
      quotaResetHint: '1–28 so it is valid in every month.',
      quotaModeLabel: 'Counting mode',
      modeTotal: 'Download + upload',
      modeDownload: 'Download only',
      quotaSaveButton: 'Save settings',
      quotaUsedOf: 'used of {target} target ({percent})',
      quotaPeriodMode: 'Period {start} – {end} · mode {mode}',
      quotaRemaining: 'Estimated remaining',
      quotaRemainingExceeded: '0 B (target exceeded)',
      quotaAverage: 'Daily average',
      quotaAverageValue: '{avg}/day',
      quotaProjected: 'Projected period end',
      quotaDaysRecorded: 'Recorded days',
      quotaDaysRecordedValue: '{days} of {total} days',
      quotaOpeningIncluded: 'Includes {total} opening balance in this period.',
      quotaWarning80: 'Usage has passed 80% of the estimated target.',
      quotaWarning90: 'Usage has passed 90% of the estimated target.',
      quotaWarningExceeded: 'Usage has reached or exceeded the estimated target.',
      quotaLocalNote: 'Local estimate from the router counter.',
      quotaFormSaving: 'Saving settings...',
      quotaFormSaved: 'Settings saved.',
      quotaFormErrorReset: 'Reset day must be between 1 and 28.',
      quotaFormErrorTargetNegative: 'Quota target must be a non-negative number.',
      quotaFormErrorTargetZero: 'Enter a target greater than 0 to enable the estimate.',
      quotaFormErrorTargetLarge: 'Quota target is too large.',
      quotaFormErrorSave: 'Failed to save settings.',
      toastSaved: 'Quota estimate settings saved.',
      toastRangeRequired: 'Fill in the start and end dates.',
      toastRangeOrder: 'End date cannot be before start date.',
      exportTitle: 'Daily Data Export',
      exportDesc: 'Daily CSV with raw bytes for the selected range.',
      exportButton: 'Download CSV',
      footerNotePrefix: 'Data is stored locally in SQLite. No telemetry or external assets. Timezone ',
      footerUpdatedDefault: 'Not updated yet.',
      footerUpdatedAt: 'Last updated {time} · last sample {sample}.',
      footerSampleNone: 'none yet',
      helpButtonAria: 'Help and explanations',
      helpClose: 'Close help',
      helpTitle: 'Help & Explanations',
      helpIntro: 'How WanMeter reads and calculates home internet usage.',
      helpSectionCountingTitle: 'How usage is counted',
      helpSectionCountingText: 'The first sample becomes the opening balance from the router counter. Total is the previous period baseline plus the current counter. Counter increases are recorded as daily and hourly deltas. When the counter drops due to a router reset, the last counter is moved into the baseline so total and monthly reports continue instead of restarting from zero. A 32-bit wrap is counted across the 2^32 boundary.',
      helpSectionOpeningTitle: 'Opening balance',
      helpSectionOpeningText: 'The opening balance is the router counter value at the first reading and is not claimed as one specific day of usage because the start of the router counter period is unknown. It is shown separately, included once in a range or month containing its recorded date, and never duplicated in later ranges.',
      helpSectionQuotaTitle: 'Quota / FUP estimate',
      helpSectionQuotaText: 'The quota calculation is a local estimate from the router counter, not the provider official remaining quota. The period starts on the configured reset day (1–28). You can choose download only or download + upload. Average and projection use recorded days only. Visual warning thresholds are 80%, 90%, and 100%.',
      helpSectionDataTitle: 'Data and time',
      helpSectionDataText: 'Data is stored persistently in local SQLite and survives STB or router reboots. Daily dates follow the configured timezone (default Asia/Jakarta). Deltas are attributed to the sample receive time, so day boundaries can be off by up to about one polling interval. Daily and monthly aggregates are kept permanently; hourly buckets and collector events follow retention (default 90 days). Days without samples are shown as no data, not 0 B.',
      helpSectionSecurityTitle: 'UPnP and security',
      helpSectionSecurityText: 'WanMeter only reads GetTotalBytesReceived and GetTotalBytesSent; it never creates or removes port mappings or changes router configuration. The dashboard is intended for a trusted LAN. Enable token/Basic authentication before remote access through VPN, Tailscale, or Cloudflare Tunnel + Access; do not port-forward the dashboard directly.',
      helpSectionLimitsTitle: 'Accuracy limitations',
      helpSectionLimitsText: 'Router counters can differ from provider accounting due to PPPoE/Ethernet overhead, retransmissions, and provider metering methods. Some routers use 32-bit or 64-bit counters with different accuracy. If the STB and router power off together, a small amount of traffic around the restart may be lost or counted from the router initial counter. Per-device data is not available from the WAN counter.',
      statusOk: 'Collector healthy',
      statusError: 'Collector error',
      statusStale: 'Collector data stale',
      statusNoData: 'Waiting for first sample',
      pollingSummary: 'Router polling {poll} · {time} ({tz})',
      noSampleYet: 'No sample yet',
      speedLabel: 'Download {down} · Upload {up}',
      waitingInterval: 'Waiting for next interval',
      resetWrapValue: '{reset} reset · {wrap} wrap',
      notStartedYet: 'Not started',
      collectorErrorText: 'Collector error: {message}{at}. Last known data remains displayed.',
      atTime: ' at {time}',
      statusNoteNoData: 'No sample from the router yet. Check router UPnP or fallback URL.',
      statusNoteStale: 'Last sample is older than the polling interval.',
      eventOpening: 'Opening balance',
      eventReset: 'Reset',
      eventWrap: 'Wrap',
      eventError: 'Error',
      eventRecovery: 'Recovered',
      noDataYet: 'No data yet',
      totalFootNoData: 'No data yet. Waiting for the first sample.',
      totalFootOpening: 'Includes opening balance {total} ({date}).',
      totalFootDefault: 'Cumulative total from router counter and local records.',
      rangeFootNoData: '{start} – {end} · no data yet.',
      rangeFoot: '{start} – {end} · {days} recorded days · avg {avg}/day{suffix}',
      includingOpeningSuffix: ' · including opening balance',
      todayFootNoData: 'No data yet for today.',
      todayFootOpening: 'Includes opening balance {total} recorded today.',
      todayFootDefault: 'Today delta up to the last sample.',
      monthFootNoData: 'No data yet this month.',
      monthFootOpening: 'Includes opening balance {total} ({date}) · {days} recorded days.',
      monthFootDefault: '{days} recorded days · avg {avg}/day.',
      periodSummaryNoData: '{start} – {end} · no data in this range.',
      periodSummary: '{start} – {end} · {days} of {rangeDays} days recorded · avg {avg}/day.',
      rangeOpeningNotice: 'This range includes opening balance {total} (download {dl}, upload {ul}) recorded {date}.',
      dailySubtitle: '{start} – {end} · {days} recorded days{suffix}',
      dailyDeltaSuffix: ' · chart uses daily deltas',
      hourlySubtitle: '{date} · {hours} recorded hours',
      hourlyOpeningNote: 'This date includes {total} opening balance; not included in the hourly chart.',
      tooltipNoData: 'No data yet',
      tooltipDailyTotal: 'Daily total',
      tooltipOpening: 'Opening balance',
      tooltipTotal: 'Total',
      tooltipMonthlyTotal: 'Monthly total',
      monthHeaderMonth: 'Month',
      totalLabel: 'Total',
      monthlyOpeningSub: 'including {total} opening balance',
      durationSec: '{value} s',
      durationMin: '{value} min',
      durationHour: '{value} h',
      globalError: 'Failed to load data: {msg}. Last known data remains displayed.',
      authError: 'Authentication required. Reload the page and enter a valid token or credential.',
      connectionError: 'cannot connect to WanMeter server'
    }
  };

  var MONTHS = {
    id: {
      short: ['Jan', 'Feb', 'Mar', 'Apr', 'Mei', 'Jun', 'Jul', 'Agu', 'Sep', 'Okt', 'Nov', 'Des'],
      long: ['Januari', 'Februari', 'Maret', 'April', 'Mei', 'Juni', 'Juli', 'Agustus', 'September', 'Oktober', 'November', 'Desember']
    },
    en: {
      short: ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'],
      long: ['January', 'February', 'March', 'April', 'May', 'June', 'July', 'August', 'September', 'October', 'November', 'December']
    }
  };

  var EVENT_KEYS = {
    opening: 'eventOpening',
    reset: 'eventReset',
    wrap: 'eventWrap',
    error: 'eventError',
    recovery: 'eventRecovery'
  };

  var ALLOWED_POLL = [10, 30, 60];
  var ALLOWED_THEMES = ['auto', 'light', 'dark'];

  var state = {
    lang: 'id',
    theme: 'auto',
    pollIntervalSeconds: 60,
    pollSelectSynced: false,
    savingPoll: false,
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
    formSignature: '',
    savingQuota: false,
    loading: false,
    hasRendered: false
  };

  function $(id) {
    return document.getElementById(id);
  }

  function t(key, vars) {
    var dict = I18N[state.lang] || I18N.id;
    var text = dict[key];
    if (text === undefined) {
      text = I18N.id[key];
    }
    if (text === undefined) {
      return key;
    }
    if (vars) {
      text = text.replace(/\{(\w+)\}/g, function (m, name) {
        return Object.prototype.hasOwnProperty.call(vars, name) ? String(vars[name]) : m;
      });
    }
    return text;
  }

  function locale() {
    return state.lang === 'en' ? 'en-GB' : 'id-ID';
  }

  function decimalSep() {
    return state.lang === 'en' ? '.' : ',';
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
    return s.replace('.', decimalSep());
  }

  function formatPlainNumber(value, digits) {
    var s = Number(value).toFixed(digits);
    if (s.indexOf('.') >= 0) {
      s = s.replace(/0+$/, '').replace(/\.$/, '');
    }
    return s === '' || s === '-0' ? '0' : s;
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
    var months = MONTHS[state.lang] || MONTHS.id;
    return d + ' ' + months.short[m - 1] + ' ' + y;
  }

  function formatMonthID(monthStr) {
    if (!monthStr || monthStr.length < 7) {
      return '-';
    }
    var y = Number(monthStr.slice(0, 4));
    var m = Number(monthStr.slice(5, 7));
    var months = MONTHS[state.lang] || MONTHS.id;
    return months.short[m - 1] + ' ' + y;
  }

  function formatMonthLongID(monthStr) {
    if (!monthStr || monthStr.length < 7) {
      return '-';
    }
    var y = Number(monthStr.slice(0, 4));
    var m = Number(monthStr.slice(5, 7));
    var months = MONTHS[state.lang] || MONTHS.id;
    return months.long[m - 1] + ' ' + y;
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
      return new Intl.DateTimeFormat(locale(), {
        dateStyle: 'medium',
        timeStyle: 'medium',
        timeZone: state.timezone || 'Asia/Jakarta'
      }).format(d);
    } catch (e) {
      return d.toLocaleString(locale());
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
      return new Intl.DateTimeFormat(locale(), {
        dateStyle: 'medium',
        timeStyle: 'short',
        timeZone: state.timezone || 'Asia/Jakarta'
      }).format(d);
    } catch (e) {
      return d.toLocaleString(locale());
    }
  }

  function formatDuration(seconds) {
    var s = Number(seconds);
    if (!isFinite(s) || s <= 0) {
      return '-';
    }
    if (s < 60) {
      return t('durationSec', { value: formatDecimal(s, 1) });
    }
    var m = s / 60;
    if (m < 60) {
      return t('durationMin', { value: formatDecimal(m, 1) });
    }
    return t('durationHour', { value: formatDecimal(m / 60, 1) });
  }

  function addDays(dateStr, delta) {
    var parts = dateStr.split('-');
    var d = new Date(Date.UTC(Number(parts[0]), Number(parts[1]) - 1, Number(parts[2]) + delta));
    return d.getUTCFullYear() + '-' + pad2(d.getUTCMonth() + 1) + '-' + pad2(d.getUTCDate());
  }

  function monthStart(dateStr) {
    return dateStr.slice(0, 7) + '-01';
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

  function presetLabel(preset) {
    switch (preset) {
      case 'today': return t('presetToday');
      case '7d': return t('preset7d');
      case '30d': return t('preset30d');
      case 'month': return t('presetMonth');
      case 'lastmonth': return t('presetLastMonth');
      default: return t('presetCustom');
    }
  }

  function applyStaticTranslations() {
    document.documentElement.lang = state.lang;
    document.title = 'WanMeter - ' + t('appTitle');
    var nodes = document.querySelectorAll('[data-i18n]');
    for (var i = 0; i < nodes.length; i++) {
      nodes[i].textContent = t(nodes[i].getAttribute('data-i18n'));
    }
    var placeholders = document.querySelectorAll('[data-i18n-placeholder]');
    for (var p = 0; p < placeholders.length; p++) {
      placeholders[p].setAttribute('placeholder', t(placeholders[p].getAttribute('data-i18n-placeholder')));
    }
    var arias = document.querySelectorAll('[data-i18n-aria-label]');
    for (var a = 0; a < arias.length; a++) {
      arias[a].setAttribute('aria-label', t(arias[a].getAttribute('data-i18n-aria-label')));
    }
    var titles = document.querySelectorAll('[data-i18n-title]');
    for (var tt = 0; tt < titles.length; tt++) {
      titles[tt].setAttribute('title', t(titles[tt].getAttribute('data-i18n-title')));
    }
    var helpBtn = $('help-button');
    if (helpBtn) {
      helpBtn.setAttribute('title', t('helpButtonAria'));
    }
    if ($('poll-select')) {
      syncPollSelect(state.pollIntervalSeconds);
    }
    updateStatusToggle();
  }

  function updateStatusToggle() {
    var btn = $('status-toggle');
    var panel = $('status');
    if (!btn || !panel) {
      return;
    }
    var collapsed = panel.classList.contains('collapsed');
    var label = t(collapsed ? 'statusToggleShow' : 'statusToggleHide');
    btn.setAttribute('aria-expanded', collapsed ? 'false' : 'true');
    btn.setAttribute('aria-label', label);
    btn.setAttribute('title', label);
  }

  function setStatusCollapsed(collapsed) {
    var panel = $('status');
    if (!panel) {
      return;
    }
    panel.classList.toggle('collapsed', !!collapsed);
    updateStatusToggle();
  }

  function setPrefsOpen(open) {
    document.body.classList.toggle('prefs-open', !!open);
    var btn = $('prefs-toggle');
    if (btn) {
      btn.setAttribute('aria-expanded', open ? 'true' : 'false');
    }
  }

  function loadPreferences() {
    try {
      var lang = localStorage.getItem('wanmeter.lang');
      if (lang === 'id' || lang === 'en') {
        state.lang = lang;
      }
      var theme = localStorage.getItem('wanmeter.theme');
      if (ALLOWED_THEMES.indexOf(theme) >= 0) {
        state.theme = theme;
      }
      var poll = parseInt(localStorage.getItem('wanmeter.pollInterval'), 10);
      if (ALLOWED_POLL.indexOf(poll) >= 0) {
        state.pollIntervalSeconds = poll;
      }
    } catch (e) {
      // localStorage may be unavailable; use defaults
    }
  }

  function savePreference(key, value) {
    try {
      localStorage.setItem(key, String(value));
    } catch (e) {
      // ignore storage errors
    }
  }

  function applyTheme() {
    document.documentElement.setAttribute('data-theme', state.theme);
    if (state.hasRendered) {
      renderCharts();
    }
  }

  function setLanguage(lang) {
    state.lang = lang === 'en' ? 'en' : 'id';
    savePreference('wanmeter.lang', state.lang);
    $('language-select').value = state.lang;
    applyStaticTranslations();
    renderPeriod(); // refresh preset labels even when data absent
    var formMsg = $('quota-form-message');
    formMsg.textContent = '';
    formMsg.className = 'form-message';
    if (state.status) {
      renderAll();
    }
  }

  function setTheme(theme) {
    if (ALLOWED_THEMES.indexOf(theme) < 0) {
      theme = 'auto';
    }
    state.theme = theme;
    savePreference('wanmeter.theme', theme);
    $('theme-select').value = theme;
    applyTheme();
  }

  function syncPollSelect(seconds) {
    var select = $('poll-select');
    if (!select) {
      return;
    }
    var n = Math.round(Number(seconds));
    if (!isFinite(n) || n < 10) {
      return;
    }
    var val = String(n);
    var existing = null;
    for (var i = 0; i < select.options.length; i++) {
      if (select.options[i].value === val) {
        existing = select.options[i];
        break;
      }
    }
    if (!existing) {
      var opt = document.createElement('option');
      opt.value = val;
      opt.setAttribute('data-dynamic-option', '1');
      opt.textContent = formatDuration(n);
      select.appendChild(opt);
    } else if (existing.getAttribute('data-dynamic-option') === '1') {
      existing.textContent = formatDuration(n);
    }
    select.value = val;
  }

  async function handlePollIntervalChange() {
    var select = $('poll-select');
    var n = parseInt(select.value, 10);
    var prev = state.pollIntervalSeconds;
    if (!isFinite(n) || n < 10) {
      select.value = String(prev);
      return;
    }
    if (n === prev) {
      return;
    }
    state.savingPoll = true;
    try {
      var saved = await api('/api/settings', {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ poll_interval_seconds: n })
      });
      state.settings = Object.assign({}, state.settings || {}, saved);
      state.pollIntervalSeconds = saved.poll_interval_seconds || n;
      if (state.status) {
        state.status.poll_interval_seconds = state.pollIntervalSeconds;
      }
      savePreference('wanmeter.pollInterval', state.pollIntervalSeconds);
      syncPollSelect(state.pollIntervalSeconds);
      if (state.status) {
        renderStatus();
      }
      scheduleRefresh();
      showToast(t('pollIntervalSaved', { interval: formatDuration(state.pollIntervalSeconds) }));
    } catch (e) {
      select.value = String(prev);
      showToast(t('pollIntervalError') + (e.message ? ': ' + e.message : ''));
    } finally {
      state.savingPoll = false;
    }
  }

  async function api(path, options) {
    var opts = Object.assign({ cache: 'no-store', credentials: 'same-origin' }, options || {});
    var res;
    try {
      res = await fetch(path, opts);
    } catch (e) {
      throw new Error(t('connectionError'));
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
    var msg = err.message || 'error';
    if (err.status === 401) {
      el.textContent = t('authError');
    } else {
      el.textContent = t('globalError', { msg: msg });
    }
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
      el.textContent = t('noDataYet');
      el.classList.add('no-data');
    }
  }

  function setSplit(idPrefix, totals, hasData) {
    setText(idPrefix + '-download', hasData ? formatBytes(totals.received) : '-');
    setText(idPrefix + '-upload', hasData ? formatBytes(totals.sent) : '-');
  }

  async function refreshAll(initial) {
    if (state.loading) {
      return;
    }
    state.loading = true;
    try {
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
      if (!state.savingPoll && status.poll_interval_seconds) {
        var backendPoll = Math.round(status.poll_interval_seconds);
        if (backendPoll >= 10 && backendPoll !== state.pollIntervalSeconds) {
          state.pollIntervalSeconds = backendPoll;
          savePreference('wanmeter.pollInterval', backendPoll);
          syncPollSelect(backendPoll);
          scheduleRefresh();
        } else if (!state.pollSelectSynced) {
          syncPollSelect(state.pollIntervalSeconds);
        }
        state.pollSelectSynced = true;
      }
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
      state.hasRendered = true;
      showGlobalError(null);
    } finally {
      state.loading = false;
    }
    renderAll();
    if (initial) {
      scheduleRefresh();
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

  function scheduleRefresh() {
    clearTimeout(state.refreshTimer);
    var delay = Math.max(5000, Math.min(15000, state.pollIntervalSeconds * 1000));
    state.refreshTimer = setTimeout(async function () {
      try {
        await refreshAll(false);
      } catch (e) {
        showGlobalError(e);
      } finally {
        scheduleRefresh();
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
    var badge = $('status-badge');
    var subtitle = $('status-subtitle');
    var stateTitle = t('statusNoData');
    var badgeClass = 'badge-neutral';
    if (stateName === 'ok') {
      stateTitle = t('statusOk');
      badgeClass = 'badge-ok';
    } else if (stateName === 'error') {
      stateTitle = t('statusError');
      badgeClass = 'badge-danger';
    } else if (stateName === 'stale') {
      stateTitle = t('statusStale');
      badgeClass = 'badge-warn';
    }
    badge.textContent = stateTitle;
    badge.className = 'badge ' + badgeClass;
    subtitle.textContent = t('pollingSummary', {
      poll: formatDuration(st.poll_interval_seconds),
      time: st.local_time || '-',
      tz: st.timezone || state.timezone
    });

    setText('status-last-sample', st.last_sample_at ? formatDateTimeShort(st.last_sample_at) : t('noSampleYet'));
    if (st.has_data && st.last_interval_seconds > 0) {
      setText('status-speed', t('speedLabel', {
        down: formatMbps(st.last_interval_speed.download_mbps),
        up: formatMbps(st.last_interval_speed.upload_mbps)
      }));
    } else if (st.has_data) {
      setText('status-speed', t('waitingInterval'));
    } else {
      setText('status-speed', '-');
    }
    setText('status-reset-wrap', t('resetWrapValue', { reset: String(st.reset_count || 0), wrap: String(st.wrap_count || 0) }));
    setText('status-first', st.first_recorded_at ? formatDateTimeShort(st.first_recorded_at) : t('notStartedYet'));

    var errorEl = $('collector-error');
    if (st.last_error) {
      var at = st.last_error_at ? t('atTime', { time: formatDateTime(st.last_error_at) }) : '';
      errorEl.textContent = t('collectorErrorText', { message: st.last_error, at: at });
      errorEl.hidden = false;
    } else {
      errorEl.hidden = true;
      errorEl.textContent = '';
    }
    var note = $('status-note');
    if (stateName === 'no_data' && !st.last_error) {
      note.textContent = t('statusNoteNoData');
      note.hidden = false;
    } else if (stateName === 'stale') {
      note.textContent = t('statusNoteStale');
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
        var label = t(EVENT_KEYS[ev.type] || ev.type);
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
      setText('total-foot', t('totalFootNoData'));
    } else if (openingKnown) {
      setText('total-foot', t('totalFootOpening', {
        total: formatBytes(opening.total),
        date: formatDateID(opening.recorded_date)
      }));
    } else {
      setText('total-foot', t('totalFootDefault'));
    }

    var r = u.range;
    setText('range-tag', presetLabel(state.preset));
    var rangeHasData = r.days_recorded > 0;
    setMetric('range-value', r.total.total, rangeHasData);
    setSplit('range', rangeHasData ? r.total : { received: 0, sent: 0 }, rangeHasData);
    if (!rangeHasData) {
      setText('range-foot', t('rangeFootNoData', { start: formatDateID(r.start), end: formatDateID(r.end) }));
    } else {
      setText('range-foot', t('rangeFoot', {
        start: formatDateID(r.start),
        end: formatDateID(r.end),
        days: r.days_recorded,
        avg: formatBytes(r.average_per_day.total),
        suffix: r.opening_included ? t('includingOpeningSuffix') : ''
      }));
    }

    var today = u.today;
    setText('today-date', formatDateID(today.start));
    var todayHasData = today.days_recorded > 0;
    setMetric('today-value', today.total.total, todayHasData);
    setSplit('today', todayHasData ? today.total : { received: 0, sent: 0 }, todayHasData);
    if (!todayHasData) {
      setText('today-foot', t('todayFootNoData'));
    } else if (today.opening_included) {
      setText('today-foot', t('todayFootOpening', { total: formatBytes(today.opening.total) }));
    } else {
      setText('today-foot', t('todayFootDefault'));
    }

    var m = u.month;
    setText('month-date', formatMonthID(m.start));
    var monthHasData = m.days_recorded > 0;
    setMetric('month-value', m.total.total, monthHasData);
    setSplit('month', monthHasData ? m.total : { received: 0, sent: 0 }, monthHasData);
    if (!monthHasData) {
      setText('month-foot', t('monthFootNoData'));
    } else if (m.opening_included) {
      setText('month-foot', t('monthFootOpening', {
        total: formatBytes(m.opening.total),
        date: formatDateID(opening.recorded_date),
        days: m.days_recorded
      }));
    } else {
      setText('month-foot', t('monthFootDefault', {
        days: m.days_recorded,
        avg: formatBytes(m.average_per_day.total)
      }));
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
      badge.textContent = t('openingBadgeRecorded');
      badge.className = 'badge badge-info';
      setText('opening-total', formatBytes(op.total));
      setText('opening-download', formatBytes(op.received));
      setText('opening-upload', formatBytes(op.sent));
      setText('opening-date', t('openingDateRecorded', { time: formatDateTime(op.recorded_at) }));
      setText('opening-note', t('openingNoteRecorded'));
    } else {
      badge.textContent = t('openingBadgeMissing');
      badge.className = 'badge badge-neutral';
      setText('opening-total', '-');
      setText('opening-download', '-');
      setText('opening-upload', '-');
      setText('opening-date', '');
      setText('opening-note', t('openingNoteWaiting'));
    }
  }

  function renderPeriod() {
    var buttons = document.querySelectorAll('[data-preset]');
    for (var i = 0; i < buttons.length; i++) {
      buttons[i].classList.toggle('active', buttons[i].getAttribute('data-preset') === state.preset);
      buttons[i].textContent = presetLabel(buttons[i].getAttribute('data-preset'));
    }
    var u = state.usage;
    if (!u) {
      return;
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
      setText('period-summary', t('periodSummary', {
        start: formatDateID(r.start),
        end: formatDateID(r.end),
        days: r.days_recorded,
        rangeDays: r.days_in_range,
        avg: formatBytes(r.average_per_day.total)
      }));
    } else {
      setText('period-summary', t('periodSummaryNoData', {
        start: formatDateID(r.start),
        end: formatDateID(r.end)
      }));
    }
    var noteEl = $('range-opening-note');
    if (r.opening_included && u.opening && u.opening.known) {
      noteEl.textContent = t('rangeOpeningNotice', {
        total: formatBytes(u.opening.total),
        dl: formatBytes(u.opening.received),
        ul: formatBytes(u.opening.sent),
        date: formatDateID(u.opening.recorded_date)
      });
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
      $('quota-value').value = formatPlainNumber(Math.round(value * 1e6) / 1e6, 6);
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
      badge.textContent = t('quotaBadgeOff');
      badge.className = 'badge badge-neutral';
      display.innerHTML = '<p class="muted">' + t('quotaDisabledText') + '</p>';
      return;
    }
    if (!q) {
      display.innerHTML = '<p class="muted">' + t('quotaLoading') + '</p>';
      return;
    }
    var warning = q.warning_level || 'ok';
    var warningText = '';
    var badgeText = t('quotaBadgeInTarget');
    var badgeClass = 'badge-ok';
    if (warning === 'warning80') {
      badgeText = t('quotaBadge80');
      badgeClass = 'badge-warn';
      warningText = t('quotaWarning80');
    } else if (warning === 'warning90') {
      badgeText = t('quotaBadge90');
      badgeClass = 'badge-warn';
      warningText = t('quotaWarning90');
    } else if (warning === 'exceeded') {
      badgeText = t('quotaBadgeExceeded');
      badgeClass = 'badge-danger';
      warningText = t('quotaWarningExceeded');
    }
    badge.textContent = badgeText;
    badge.className = 'badge ' + badgeClass;
    var percentClamped = Math.max(0, Math.min(100, Number(q.percent) || 0));
    var modeLabel = q.mode === 'download' ? t('modeDownload') : t('modeTotal');
    var html = '';
    html += '<div class="quota-topline">';
    html += '<span class="quota-used">' + formatBytes(q.used_bytes) + '</span>';
    html += '<span class="quota-target">' + t('quotaUsedOf', { target: formatBytes(q.quota_target_bytes), percent: formatPercent(q.percent) }) + '</span>';
    html += '</div>';
    html += '<progress class="quota-progress ' + warning + '" max="100" value="' + percentClamped + '" aria-label="' + t('quotaTitle') + '"></progress>';
    html += '<p class="muted small">' + t('quotaPeriodMode', { start: formatDateID(q.period_start), end: formatDateID(q.period_end), mode: modeLabel }) + '</p>';
    html += '<div class="quota-meta">';
    html += '<div class="quota-meta-item"><span class="label">' + t('quotaRemaining') + '</span><strong>' + (warning === 'exceeded' ? t('quotaRemainingExceeded') : formatBytes(q.remaining_bytes)) + '</strong></div>';
    html += '<div class="quota-meta-item"><span class="label">' + t('quotaAverage') + '</span><strong>' + t('quotaAverageValue', { avg: formatBytes(q.average_per_day) }) + '</strong></div>';
    html += '<div class="quota-meta-item"><span class="label">' + t('quotaProjected') + '</span><strong>' + formatBytes(q.projected_bytes) + '</strong></div>';
    html += '<div class="quota-meta-item"><span class="label">' + t('quotaDaysRecorded') + '</span><strong>' + t('quotaDaysRecordedValue', { days: q.days_recorded, total: q.days_in_period }) + '</strong></div>';
    html += '</div>';
    if (q.opening_included) {
      html += '<p class="muted small">' + t('quotaOpeningIncluded', { total: formatBytes(q.opening_bytes.total) }) + '</p>';
    }
    if (warningText) {
      html += '<div class="quota-warning ' + warning + '">' + warningText + '</div>';
    }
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
    [t('monthHeaderMonth'), t('metricDownload'), t('metricUpload'), t('totalLabel')].forEach(function (label) {
      var cell = document.createElement('span');
      cell.textContent = label;
      if (label !== t('monthHeaderMonth')) {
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
        sub.textContent = t('monthlyOpeningSub', { total: formatBytes(m.opening.total) });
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
      var version = state.status.version || '';
      if (version) {
        setText('sidebar-version', 'WanMeter ' + version);
      }
      setText('footer-updated', t('footerUpdatedAt', {
        time: formatDateTime(state.status.now),
        sample: state.status.last_sample_at ? formatDateTime(state.status.last_sample_at) : t('footerSampleNone')
      }));
    } else {
      setText('footer-updated', t('footerUpdatedDefault'));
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

  function chartPalette() {
    var cs = getComputedStyle(document.documentElement);
    function val(name, fallback) {
      var v = cs.getPropertyValue(name).trim();
      return v || fallback;
    }
    return {
      grid: val('--chart-grid', '#dfe6ef'),
      text: val('--chart-text', '#6b7a90'),
      baseline: val('--chart-baseline', '#c5d0de'),
      hover: val('--chart-hover', 'rgba(37, 99, 235, 0.07)'),
      marker: val('--chart-marker', '#94a3b8'),
      download: val('--download', '#2563eb'),
      upload: val('--upload', '#0f766e')
    };
  }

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
    var palette = chartPalette();
    ctx.clearRect(0, 0, w, h);
    if (!items || items.length === 0) {
      canvas._layout = null;
      return;
    }
    var font = (w < 420 ? 10 : 11) + 'px system-ui, -apple-system, "Segoe UI", Roboto, Arial, sans-serif';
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

    for (var g = 0; g <= 4; g++) {
      var gy = pad.top + plotH * (1 - g / 4);
      ctx.strokeStyle = palette.grid;
      ctx.beginPath();
      ctx.moveTo(pad.left, Math.round(gy) + 0.5);
      ctx.lineTo(w - pad.right, Math.round(gy) + 0.5);
      ctx.stroke();
      ctx.fillStyle = palette.text;
      ctx.textAlign = 'right';
      ctx.textBaseline = 'middle';
      ctx.fillText(formatBytes(maxVal * g / 4), pad.left - 6, gy);
    }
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
        ctx.fillStyle = palette.hover;
        ctx.fillRect(pad.left + slot * i, pad.top, slot, plotH);
      }
      if (dl > 0) {
        ctx.fillStyle = palette.download;
        ctx.fillRect(x, pad.top + plotH - dlH, barW, dlH);
      }
      if (ul > 0) {
        ctx.fillStyle = palette.upload;
        var ulBottom = pad.top + plotH - dlH;
        ctx.fillRect(x, ulBottom - ulH, barW, ulH);
      }
      if (dl <= 0 && ul <= 0 && it.recorded) {
        ctx.fillStyle = palette.marker;
        ctx.fillRect(x, pad.top + plotH - 2, barW, 2);
      }
    });
    ctx.strokeStyle = palette.baseline;
    ctx.beginPath();
    ctx.moveTo(pad.left, pad.top + plotH + 0.5);
    ctx.lineTo(w - pad.right, pad.top + plotH + 0.5);
    ctx.stroke();
    var maxLabels = Math.max(2, Math.floor(plotW / (w < 420 ? 48 : 60)));
    var step = options.labelStep || Math.max(1, Math.ceil(items.length / maxLabels));
    ctx.fillStyle = palette.text;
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
      return html + '<div class="tip-muted">' + t('tooltipNoData') + '</div>';
    }
    html += '<div class="tip-row"><span class="tip-muted">' + t('metricDownload') + '</span><span>' + formatBytes(day.received) + '</span></div>';
    html += '<div class="tip-row"><span class="tip-muted">' + t('metricUpload') + '</span><span>' + formatBytes(day.sent) + '</span></div>';
    html += '<div class="tip-row"><span class="tip-muted">' + t('tooltipDailyTotal') + '</span><span>' + formatBytes(day.total) + '</span></div>';
    if (day.opening) {
      html += '<div class="tip-row"><span class="tip-muted">' + t('tooltipOpening') + '</span><span>' + formatBytes(day.opening.total) + '</span></div>';
    }
    return html;
  }

  function hourlyItemTooltip(date, hour) {
    var html = '<strong>' + formatDateID(date) + ' · ' + hour.label + ':00</strong>';
    if (!hour.recorded) {
      return html + '<div class="tip-muted">' + t('tooltipNoData') + '</div>';
    }
    html += '<div class="tip-row"><span class="tip-muted">' + t('metricDownload') + '</span><span>' + formatBytes(hour.received) + '</span></div>';
    html += '<div class="tip-row"><span class="tip-muted">' + t('metricUpload') + '</span><span>' + formatBytes(hour.sent) + '</span></div>';
    html += '<div class="tip-row"><span class="tip-muted">' + t('tooltipTotal') + '</span><span>' + formatBytes(hour.total) + '</span></div>';
    return html;
  }

  function monthlyItemTooltip(m) {
    var open = m.opening || null;
    var dl = m.received + (open ? open.received : 0);
    var ul = m.sent + (open ? open.sent : 0);
    var html = '<strong>' + formatMonthLongID(m.month) + '</strong>';
    if (!m.recorded) {
      return html + '<div class="tip-muted">' + t('tooltipNoData') + '</div>';
    }
    html += '<div class="tip-row"><span class="tip-muted">' + t('metricDownload') + '</span><span>' + formatBytes(dl) + '</span></div>';
    html += '<div class="tip-row"><span class="tip-muted">' + t('metricUpload') + '</span><span>' + formatBytes(ul) + '</span></div>';
    html += '<div class="tip-row"><span class="tip-muted">' + t('tooltipMonthlyTotal') + '</span><span>' + formatBytes(m.total_including_opening) + '</span></div>';
    if (open) {
      html += '<div class="tip-row"><span class="tip-muted">' + t('tooltipOpening') + '</span><span>' + formatBytes(open.total) + '</span></div>';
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
    subtitle.textContent = t('dailySubtitle', {
      start: formatDateID(data.start),
      end: formatDateID(data.end),
      days: recordedDays,
      suffix: data.days && data.days.length > 1 ? t('dailyDeltaSuffix') : ''
    });
    if (recordedDays === 0) {
      empty.hidden = false;
      empty.textContent = t('dailyEmpty');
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
    subtitle.textContent = t('hourlySubtitle', { date: formatDateID(data.date), hours: recorded });
    if (note) {
      if (data.opening) {
        note.textContent = t('hourlyOpeningNote', { total: formatBytes(data.opening.total) });
        note.hidden = false;
      } else {
        note.hidden = true;
        note.textContent = '';
      }
    }
    if (recorded === 0) {
      empty.hidden = false;
      empty.textContent = t('hourlyEmpty');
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
      empty.textContent = t('monthlyEmpty');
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
      showToast(t('toastRangeRequired'));
      return;
    }
    if (start > end) {
      showToast(t('toastRangeOrder'));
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
      quotaFormMessage(t('quotaFormErrorReset'), 'error');
      return;
    }
    var value = rawValue === '' ? 0 : Number(rawValue);
    if (!isFinite(value) || value < 0) {
      quotaFormMessage(t('quotaFormErrorTargetNegative'), 'error');
      return;
    }
    if (enabled && value <= 0) {
      quotaFormMessage(t('quotaFormErrorTargetZero'), 'error');
      return;
    }
    var gb = unit === 'TB' ? value * 1000 : value;
    if (gb > 1000000) {
      quotaFormMessage(t('quotaFormErrorTargetLarge'), 'error');
      return;
    }
    state.savingQuota = true;
    quotaFormMessage(t('quotaFormSaving'), '');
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
      quotaFormMessage(t('quotaFormSaved'), 'ok');
      showToast(t('toastSaved'));
      try {
        var st = await api('/api/status');
        state.status = st;
        renderStatus();
      } catch (e2) {
        // status will refresh on next cycle
      }
    } catch (e) {
      quotaFormMessage(e.message || t('quotaFormErrorSave'), 'error');
    } finally {
      state.savingQuota = false;
    }
  }

  function setupScrollSpy() {
    var links = Array.prototype.slice.call(document.querySelectorAll('.sidebar-nav .nav-link'));
    var nav = document.querySelector('.sidebar-nav');
    var entries = [];
    for (var i = 0; i < links.length; i++) {
      var href = links[i].getAttribute('href');
      var section = href && href.charAt(0) === '#' ? document.querySelector(href) : null;
      if (section) {
        entries.push({ link: links[i], section: section });
      }
    }
    var activeLink = null;
    var lockUntil = 0;

    function setActive(link, scrollNav) {
      if (activeLink === link) {
        return;
      }
      for (var j = 0; j < links.length; j++) {
        links[j].classList.toggle('active', links[j] === link);
      }
      activeLink = link;
      if (scrollNav && nav && link && nav.scrollWidth > nav.clientWidth + 1) {
        var target = link.offsetLeft - (nav.clientWidth - link.offsetWidth) / 2;
        if (typeof nav.scrollTo === 'function') {
          nav.scrollTo({ left: Math.max(0, target), behavior: 'smooth' });
        } else {
          nav.scrollLeft = Math.max(0, target);
        }
      }
    }

    function update() {
      if (!entries.length || Date.now() < lockUntil) {
        return;
      }
      var compact = window.matchMedia('(max-width: 1040px)').matches;
      var offset = compact ? Math.max(110, Math.min(260, window.innerHeight * 0.3)) : 130;
      var current = entries[0];
      for (var k = 0; k < entries.length; k++) {
        if (entries[k].section.getBoundingClientRect().top <= offset) {
          current = entries[k];
        }
      }
      setActive(current.link, true);
    }

    for (var n = 0; n < links.length; n++) {
      links[n].addEventListener('click', function () {
        lockUntil = Date.now() + 800;
        setActive(this, true);
        setPrefsOpen(false);
      });
    }
    var ticking = false;
    window.addEventListener('scroll', function () {
      if (ticking) {
        return;
      }
      ticking = true;
      window.requestAnimationFrame(function () {
        ticking = false;
        update();
      });
    }, { passive: true });
    window.addEventListener('resize', update);
    update();
  }

  function openHelp() {
    var dialog = $('help-dialog');
    if (!dialog) {
      return;
    }
    if (typeof dialog.showModal === 'function') {
      if (!dialog.open) {
        dialog.showModal();
      }
    } else {
      dialog.setAttribute('open', '');
    }
  }

  function closeHelp() {
    var dialog = $('help-dialog');
    if (!dialog) {
      return;
    }
    if (typeof dialog.close === 'function') {
      dialog.close();
    } else {
      dialog.removeAttribute('open');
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
    $('language-select').addEventListener('change', function () {
      setLanguage(this.value);
    });
    $('theme-select').addEventListener('change', function () {
      setTheme(this.value);
    });
    $('poll-select').addEventListener('change', handlePollIntervalChange);
    $('status-toggle').addEventListener('click', function () {
      var panel = $('status');
      setStatusCollapsed(!panel.classList.contains('collapsed'));
    });
    $('prefs-toggle').addEventListener('click', function (ev) {
      ev.stopPropagation();
      setPrefsOpen(!document.body.classList.contains('prefs-open'));
    });
    document.addEventListener('click', function (ev) {
      if (!document.body.classList.contains('prefs-open')) {
        return;
      }
      var panel = $('sidebar-prefs');
      var btn = $('prefs-toggle');
      if (panel && panel.contains(ev.target)) {
        return;
      }
      if (btn && btn.contains(ev.target)) {
        return;
      }
      setPrefsOpen(false);
    });
    document.addEventListener('keydown', function (ev) {
      if (ev.key === 'Escape' && document.body.classList.contains('prefs-open')) {
        setPrefsOpen(false);
      }
    });
    $('help-button').addEventListener('click', openHelp);
    $('help-close').addEventListener('click', closeHelp);
    $('help-dialog').addEventListener('click', function (ev) {
      if (ev.target === this) {
        closeHelp();
      }
    });

    setupScrollSpy();

    try {
      var mq = window.matchMedia('(prefers-color-scheme: dark)');
      if (mq.addEventListener) {
        mq.addEventListener('change', function () {
          if (state.theme === 'auto' && state.hasRendered) {
            renderCharts();
          }
        });
      }
    } catch (e) {
      // matchMedia not available
    }

    var resizeTimer = null;
    window.addEventListener('resize', function () {
      clearTimeout(resizeTimer);
      resizeTimer = setTimeout(function () {
        if (state.hasRendered) {
          renderCharts();
        }
      }, 120);
    });

    setupTooltip('daily-chart', 'daily-tooltip', renderDailyChart);
    setupTooltip('hourly-chart', 'hourly-tooltip', renderHourlyChart);
    setupTooltip('monthly-chart', 'monthly-tooltip', renderMonthlyChart);
  }

  async function init() {
    loadPreferences();
    $('language-select').value = state.lang;
    $('theme-select').value = state.theme;
    $('poll-select').value = String(state.pollIntervalSeconds);
    applyStaticTranslations();
    applyTheme();
    setupEvents();
    try {
      await refreshAll(true);
    } catch (e) {
      showGlobalError(e);
      scheduleRefresh();
    }
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', init);
  } else {
    init();
  }
})();
