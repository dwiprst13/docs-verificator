# Blockchain Document Verification System

Sistem ini merupakan aplikasi verifikasi keaslian dokumen rekam medis menggunakan Blockchain, Digital Signature, dan QR Code. Blockchain yang dibangun adalah private, single-node prototype yang berfungsi sebagai immutable ledger untuk memastikan integritas dokumen. Jadi bukan blockchain publik, tetapi ledger prototipe untuk menjamin integritas data rekam medis menggunakan metode chaining, hashing, dan digital signature.
Tujuannya adalah membuat protoype sederhana sebuah sistem yang mencegah pemalsuan dokumen seperti rekam medis, surat sehat, atau hasil pemeriksaan yang sering dimanipulasi pada klinik atau puskesmas.

## Bagaimana Sistem Bekerja
1. Input Rekam Medis

    Admin/staff klinik memasukkan data rekam medis sederhana:

    - Nama pasien

    - Tanggal kunjungan

    - Diagnosa

    - Dokter pemeriksa

    - Nomor dokumen

2. Hashing & Digital Signature

    Sistem:

    - Membentuk konten utama dokumen

    - Menghasilkan hash (SHA-256)

    - Menandatangani hash dengan private key (digital signature)

    - Menyimpan hash + signature ke blockchain minimal sebagai ledger yang tidak bisa diubah

3. Generate PDF + QR Code

    Sistem membuat dokumen PDF yang berisi:

    - Data rekam medis

    - QR Code unik berisi URL verifikasi

    - Signature dan ID dokumen

    - PDF dapat dicetak dan ditandatangani basah tanpa mengubah keasliannya.

## Verifikasi oleh User Umum

    User cukup scan QR pada dokumen → diarahkan ke halaman verifikasi publik.

    Server akan:

    - Mengecek ID dokumen

    - Mengambil hash & signature dari blockchain

    - Menghitung ulang hash dari data resmi

    - Memverifikasi signature menggunakan public key

    - Menampilkan status:

        - VALID => Dokumen asli
        - INVALID => Dokumen palsu / telah diubah

    - User cukup mencocokkan data yang tampil dengan dokumen fisik untuk memastikan tidak ditempel QR dari dokumen lain.

## Teknologi yang Digunakan

    - Golang (Gin Framework), Backend & API

    - Blockchain Minimal, Immutable ledger (block, prevHash, timestamp)

    - SHA-256, Hash konten utama

    - RSA/ECDSA, Digital signature

    - QR Code Generator, Untuk verifikasi publik

    - PDF Generator, Dokumen resmi untuk dicetak

    - PostgreSQL / SQLite, Penyimpanan metadata

## Fitur Utama

    - Anti pemalsuan dokumen

    - QR Code yang tidak bisa digunakan di dokumen lain

    - Verifikasi real-time melalui website

    - Dokumen tetap valid meskipun ditandatangani basah

    - Blockchain prototipe yang mudah diuji dan dianalisis

    - Sistem dapat digunakan untuk klinik, puskesmas, SMK (rapor), surat sehat, dll.