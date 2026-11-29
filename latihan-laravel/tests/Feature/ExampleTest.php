<?php

namespace Tests\Feature;

use App\Models\Mahasiswa;
use App\Models\ProgramStudi;
use App\Models\User;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Laravel\Sanctum\Sanctum;
use Tests\TestCase;

class MahasiswaApiTest extends TestCase
{
    use RefreshDatabase;

    private function buatProdi(): ProgramStudi
    {
        return ProgramStudi::create([
            'kode' => 'TK',
            'nama' => 'Teknik Komputer',
            'jenjang' => 'S1',
        ]);
    }

    private function masukSebagai(string $peran, array $kemampuan): User
    {
        $pengguna = User::factory()->create(['peran' => $peran]);
        Sanctum::actingAs($pengguna, $kemampuan);

        return $pengguna;
    }

    public function test_status_api_aktif(): void
    {
        $this->getJson('/api/status')
            ->assertStatus(200)
            ->assertJson(['sukses' => true, 'pesan' => 'API Pemweb II aktif']);
    }

    public function test_daftar_mahasiswa_menolak_permintaan_tanpa_token(): void
    {
        $this->getJson('/api/mahasiswa')->assertStatus(401);
    }

    public function test_daftar_mahasiswa_mengembalikan_struktur_yang_benar(): void
    {
        $prodi = $this->buatProdi();
        Mahasiswa::factory()->count(3)->create(['program_studi_id' => $prodi->id]);
        $this->masukSebagai('mahasiswa', ['mahasiswa:baca']);

        $this->getJson('/api/mahasiswa')
            ->assertStatus(200)
            ->assertJsonCount(3, 'data')
            ->assertJsonStructure([
                'data' => [
                    '*' => ['id', 'nim', 'nama', 'angkatan', 'ipk'],
                ],
                'meta' => ['current_page', 'last_page', 'total'],
            ]);
    }

    public function test_pencarian_berdasarkan_nama(): void
    {
        $prodi = $this->buatProdi();
        Mahasiswa::factory()->create(['program_studi_id' => $prodi->id, 'nama' => 'Andi Prasetyo']);
        Mahasiswa::factory()->create(['program_studi_id' => $prodi->id, 'nama' => 'Bunga Lestari']);
        $this->masukSebagai('mahasiswa', ['mahasiswa:baca']);

        $this->getJson('/api/mahasiswa?cari=Andi')
            ->assertStatus(200)
            ->assertJsonCount(1, 'data')
            ->assertJsonPath('data.0.nama', 'Andi Prasetyo');
    }

    public function test_menampilkan_mahasiswa_yang_tidak_ada(): void
    {
        $this->masukSebagai('mahasiswa', ['mahasiswa:baca']);

        $this->getJson('/api/mahasiswa/9999')
            ->assertStatus(404)
            ->assertJson(['sukses' => false]);
    }

    public function test_membuat_mahasiswa_dengan_data_valid(): void
    {
        $this->masukSebagai('admin', ['mahasiswa:tulis']);
        $prodi = $this->buatProdi();

        $this->postJson('/api/mahasiswa', [
            'program_studi_id' => $prodi->id,
            'nim' => 'H1A125010',
            'nama' => 'Gita Permata',
            'email' => 'gita@example.com',
            'angkatan' => 2025,
            'ipk' => 3.70,
        ])->assertStatus(201);

        $this->assertDatabaseHas('mahasiswas', ['nim' => 'H1A125010']);
    }

    public function test_membuat_mahasiswa_dengan_data_tidak_valid(): void
    {
        $this->masukSebagai('admin', ['mahasiswa:tulis']);

        $this->postJson('/api/mahasiswa', ['nama' => 'Ab'])
            ->assertStatus(422)
            ->assertJson(['sukses' => false]);
    }

    public function test_nim_duplikat_ditolak(): void
    {
        $prodi = $this->buatProdi();
        Mahasiswa::factory()->create(['program_studi_id' => $prodi->id, 'nim' => 'H1A125010']);
        $this->masukSebagai('admin', ['mahasiswa:tulis']);

        $this->postJson('/api/mahasiswa', [
            'program_studi_id' => $prodi->id,
            'nim' => 'H1A125010',
            'nama' => 'Orang Lain',
            'email' => 'lain@example.com',
            'angkatan' => 2025,
        ])
            ->assertStatus(422)
            ->assertJsonPath('galat.nim.0', 'NIM tersebut sudah terdaftar');
    }

    public function test_token_tanpa_kemampuan_tulis_tidak_boleh_menambah_data(): void
    {
        $this->masukSebagai('mahasiswa', ['mahasiswa:baca']);

        $this->postJson('/api/mahasiswa', [])->assertStatus(403);
    }

    public function test_hanya_admin_boleh_menghapus(): void
    {
        $prodi = $this->buatProdi();
        $mahasiswa = Mahasiswa::factory()->create(['program_studi_id' => $prodi->id]);

        // Bukan admin, walau tokennya punya kemampuan tulis
        $this->masukSebagai('mahasiswa', ['mahasiswa:tulis']);
        $this->deleteJson('/api/mahasiswa/' . $mahasiswa->id)->assertStatus(403);
        $this->assertDatabaseHas('mahasiswas', ['id' => $mahasiswa->id]);

        // Admin berhasil
        $this->masukSebagai('admin', ['mahasiswa:tulis']);
        $this->deleteJson('/api/mahasiswa/' . $mahasiswa->id)->assertStatus(200);
        $this->assertDatabaseMissing('mahasiswas', ['id' => $mahasiswa->id]);
    }
}