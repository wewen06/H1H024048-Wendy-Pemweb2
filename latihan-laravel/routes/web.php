<?php
 
use Illuminate\Support\Facades\Route;
use App\Http\Controllers\MahasiswaController;
 
Route::get('/salam', function () {
return 'Selamat datang di Pemrograman Web II';
});
 
Route::get('/mahasiswa/{nim}', function (string $nim) {
return 'Data mahasiswa dengan NIM ' . $nim;
});
 
Route::get('/matakuliah/{kode?}', function (?string $kode = null) {
if ($kode === null) {
return 'Menampilkan seluruh matakuliah';
}
return 'Menampilkan matakuliah kode ' . $kode;
});
 
Route::get('/semester/{angka}', function (int $angka) {
return 'Semester ke ' . $angka;
})->whereNumber('angka');
 
Route::get('/data-mahasiswa', [MahasiswaController::class,
'index'])->name('mahasiswa.index');
Route::get('/data-mahasiswa/{nim}', [MahasiswaController::class,
'show'])->name('mahasiswa.show');
 
// Tugas E.4 — sepuluh mahasiswa IPK tertinggi prodi Teknik Komputer
Route::get('/data-mahasiswa-ipk-tertinggi', [MahasiswaController::class,
'ipkTertinggi'])->name('mahasiswa.ipk-tertinggi');
 
Route::get('/cari-mahasiswa', [MahasiswaController::class, 'cari']);
 
use App\Http\Controllers\MatakuliahController;
 
Route::get('/matakuliah-data', [MatakuliahController::class, 'index'])
    ->name('matakuliah-data.index');
 
Route::get('/matakuliah-data/{kode}', [MatakuliahController::class, 'show'])
    ->name('matakuliah-data.show');
