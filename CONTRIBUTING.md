# Panduan Kontribusi Kelompok

1. Baca `README.md` sampai selesai.
2. Pastikan aplikasi dapat dijalankan di komputer masing-masing sebelum mengembangkan fitur.
3. Jangan mengubah skema database atau nama route tanpa koordinasi.
4. Kerjakan fitur pada branch terpisah: `feature/nama-fitur`.
5. Jangan commit `.env`, password, session secret, atau data pelanggan asli.
6. Buat migration baru dengan nomor berurutan jika skema berubah; jangan mengedit migration yang sudah dipakai bersama tanpa persetujuan koordinator.
7. Sebelum Pull Request, jalankan `gofmt` pada file Go yang diubah dan `go test ./...`.
8. Jelaskan fitur, cara menguji, dan screenshot bila perubahan memengaruhi UI.
9. Minta review minimal satu anggota sebelum merge ke `main`.
