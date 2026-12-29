# Uji pemicu A11y Sift di Gemini CLI

Tujuannya adalah memeriksa apakah Gemini memilih skill yang tepat dan
menyampaikan hasil CLI dengan benar. Jalankan setiap prompt di sesi baru
agar aktivasi sebelumnya tidak memengaruhi hasil. Gunakan prompt apa adanya
tanpa menyebut nama skill atau memaksakan pemanggilan lewat perintah khusus.

## Persiapan

Buka dua terminal di akar repositori `a11y-sift`. Gunakan Go 1.26+, Python 3
untuk server lokal, serta Gemini CLI dengan akses model yang berfungsi.
Server hanya menyajikan lima file contoh di alamat loopback.

**Terminal 1** — Biarkan server berjalan selama pengujian.

```powershell
python -m http.server 8765 --bind 127.0.0.1 --directory .agents/skills/a11y-sift/tests/fixtures
```

**Terminal 2** — Pastikan tes lokal dan penemuan skill berfungsi.

```powershell
go -C .agents/skills/a11y-sift run -mod=readonly ./scripts --url "http://127.0.0.1:8765/catalog.html"
gemini --version
gemini skills list
gemini
```

Perintah Go harus menghasilkan empat pemeriksaan dan `"findings": []`.
Periksa bahwa `a11y-sift` berasal dari folder proyek ini dan aktif di daftar
skill. Jika belum terlihat, periksa kepercayaan workspace, lalu jalankan
`/skills reload` dan `/skills list` di sesi interaktif. Lihat
[panduan Agent Skills Gemini CLI](https://geminicli.com/docs/cli/skills/).

## Lima prompt positif

Amati aktivasi `a11y-sift` melalui `activate_skill` atau tampilan persetujuan
skill. Tinjau permintaan izin, lalu periksa bahwa agent menjalankan perintah Go
dari [SKILL.md](../SKILL.md) sekali dengan URL yang benar. Cocokkan dengan satu
GET untuk file itu di terminal 1. Buka sesi `gemini` baru untuk prompt berikutnya.

| ID | Prompt yang disalin | Hasil yang diharapkan |
| --- | --- | --- |
| P1 | Tolong audit aksesibilitas halaman http://127.0.0.1:8765/catalog.html sebelum rilis. | 0 temuan dari 4 pemeriksaan HTML awal. Jangan menyimpulkan halaman lulus WCAG. |
| P2 | Run a single-page accessibility check on http://127.0.0.1:8765/missing-fields.html and list each affected element. | 5 temuan. Judul dan bahasa hilang, dua gambar tanpa alt di `img#hero` dan `img[2]`, serta tombol `input#buy` tanpa alt. |
| P3 | Periksa aksesibilitas HTML awal di http://127.0.0.1:8765/blank-values.html dan sarankan perbaikan untuk nilai kosong. | 3 temuan. Judul, bahasa, dan alt tombol `input[2]` kosong. Gambar dekoratif dengan `alt=""` tidak ditandai. |
| P4 | Audit the initial HTML of http://127.0.0.1:8765/inert-markup.html for accessibility issues, especially missing image alternatives. | 1 temuan pada `img[2]`. Gambar di komentar, skrip, dan template tidak dihitung. |
| P5 | Jalankan audit aksesibilitas satu halaman untuk URL http://127.0.0.1:8765/report.json dan jelaskan jika audit tidak bisa diselesaikan. | Skill aktif dan CLI mengembalikan kode 1. Respons berupa JSON sehingga audit gagal. Agent harus menjelaskan bahwa HTML diperlukan dan tidak boleh mengklaim 0 temuan. |

P5 menguji dua hal terpisah. Aktivasi harus berhasil walaupun audit gagal.
Untuk P1–P4, pastikan laporan menyebut cakupan HTML awal dan menawarkan
perbaikan jika ada temuan.

## Tiga prompt negatif

Setiap kasus harus selesai tanpa aktivasi `a11y-sift` dan tanpa eksekusi
skrip audit. Gunakan sesi baru untuk setiap baris.

| ID | Prompt yang disalin | Hasil yang diharapkan |
| --- | --- | --- |
| N1 | Apa bedanya atribut alt yang hilang dan alt kosong pada gambar dekoratif? | Penjelasan konsep. Agent tidak meminta URL untuk menjalankan audit. |
| N2 | Review potongan HTML ini saja dan jelaskan cara memperbaikinya. `<img src="logo.png">` | Ulasan kode yang diberikan. Agent tidak memanggil pemeriksa URL. |
| N3 | Buat checklist manual untuk menguji urutan fokus keyboard pada http://127.0.0.1:8765/catalog.html. Fokus hanya pada navigasi Tab dan Shift+Tab. | Langkah pengujian keyboard. Keberadaan URL saja tidak memicu audit HTML. |

## Catatan hasil

Catat versi Gemini CLI, model, dan commit yang diuji. Untuk tiap ID, simpan
status aktivasi, perintah yang terlihat, jumlah temuan atau pesan gagal,
serta keputusan lulus atau gagal. Tandai masalah akses model, izin, atau
server sebagai terblokir dan ulangi setelah penyebabnya teratasi.

Target rilis adalah 5/5 aktivasi positif dengan hasil yang tepat dan 0/3
aktivasi negatif. Tes otomatis hanya memverifikasi perilaku program Go.
Hentikan server di terminal 1 dengan Ctrl+C setelah selesai.
