# Flight Price Notifier

Sistem notifikasi harga tiket pesawat otomatis ke Telegram setiap 6 jam.
Data harga diambil dari **Amadeus API** dan dikirim via **Telegram Bot**.

## Fitur

- Pantau harga tiket untuk beberapa rute sekaligus
- Cek harga untuk beberapa tanggal ke depan (7, 14, 30 hari)
- Perbandingan harga dengan pengecekan sebelumnya (naik/turun)
- Notifikasi otomatis ke Telegram setiap 6 jam
- Gratis — jalan di GitHub Actions

## Setup

### 1. Amadeus API (Gratis)

1. Daftar di https://developers.amadeus.com
2. Buat aplikasi baru di dashboard
3. Catat **API Key** dan **API Secret**

> Free tier: 500 API calls/bulan (cukup untuk ~80 pengecekan/hari)

### 2. Telegram Bot

1. Buka Telegram, cari **@BotFather**
2. Kirim `/newbot`
3. Ikuti instruksi, beri nama bot
4. Catat **Bot Token** yang diberikan

**Mendapatkan Chat ID:**

1. Kirim pesan apapun ke bot yang baru dibuat
2. Buka URL berikut di browser:
   ```
   https://api.telegram.org/bot<TOKEN>/getUpdates
   ```
3. Cari `"chat":{"id": 123456789}` — angka itu adalah Chat ID kamu

### 3. Konfigurasi Rute

Edit `config.yaml` sesuai rute yang ingin dipantau:

```yaml
routes:
  - from: "CGK"        # Jakarta
    to: "DPS"          # Bali
    label: "Jakarta → Bali"
  - from: "CGK"
    to: "KUL"
    label: "Jakarta → Kuala Lumpur"

adults: 1
currency: "IDR"
search_days_ahead: [7, 14, 30]
```

**Kode bandara umum:**
| Kode | Bandara |
|------|---------|
| CGK  | Jakarta (Soekarno-Hatta) |
| DPS  | Bali (Ngurah Rai) |
| SUB  | Surabaya (Juanda) |
| KUL  | Kuala Lumpur |
| SIN  | Singapore (Changi) |
| BKK  | Bangkok (Suvarnabhumi) |
| NRT  | Tokyo (Narita) |
| ICN  | Seoul (Incheon) |

### 4. Jalankan Lokal (Testing)

```bash
export AMADEUS_API_KEY=xxx
export AMADEUS_API_SECRET=xxx
export TELEGRAM_BOT_TOKEN=xxx
export TELEGRAM_CHAT_ID=xxx

go run main.go
```

### 5. Deploy ke GitHub Actions (Otomatis setiap 6 jam)

1. Push repo ini ke GitHub
2. Buka **Settings → Secrets and variables → Actions**
3. Tambahkan 4 secrets:
   - `AMADEUS_API_KEY`
   - `AMADEUS_API_SECRET`
   - `TELEGRAM_BOT_TOKEN`
   - `TELEGRAM_CHAT_ID`
4. Workflow akan jalan otomatis setiap 6 jam
5. Bisa juga trigger manual dari tab **Actions → Run workflow**

## Contoh Notifikasi

```
✈️ Flight Price Update
📅 2026-02-19 18:00 WIB

🔹 Jakarta → Bali (7 hari lagi — 2026-02-26)
   Rp 850.000 — Garuda Indonesia (2h5m, Direct) ↓ Rp 150.000
   Rp 650.000 — Lion Air (2h10m, Direct)
   Rp 720.000 — Citilink (2h15m, Direct)

🔹 Jakarta → Kuala Lumpur (14 hari lagi — 2026-03-05)
   Rp 1.200.000 — Malaysia Airlines (2h30m, Direct)
   Rp 980.000 — AirAsia (2h35m, Direct)
```
