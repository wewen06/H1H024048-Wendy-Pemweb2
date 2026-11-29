<?php

namespace Tests\Feature;

use App\Models\User;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Laravel\Sanctum\Sanctum;
use Tests\TestCase;

class AuthApiTest extends TestCase
{
    use RefreshDatabase;

    public function test_login_berhasil_mengembalikan_token(): void
    {
        User::factory()->create(['email' => 'uji@example.com', 'peran' => 'admin']);

        $this->postJson('/api/auth/login', [
            'email' => 'uji@example.com',
            'password' => 'password',
        ])
            ->assertStatus(200)
            ->assertJsonStructure([
                'sukses',
                'pesan',
                'data' => [
                    'pengguna' => ['id', 'nama', 'email', 'peran'],
                    'token',
                ],
            ]);
    }

    public function test_login_dengan_kata_sandi_salah_ditolak(): void
    {
        User::factory()->create(['email' => 'uji@example.com']);

        $this->postJson('/api/auth/login', [
            'email' => 'uji@example.com',
            'password' => 'salah-semua',
        ])->assertStatus(401);
    }

    public function test_login_tanpa_data_gagal_validasi(): void
    {
        $this->postJson('/api/auth/login', [])
            ->assertStatus(422)
            ->assertJsonStructure(['galat' => ['email', 'password']]);
    }

    public function test_register_membuat_pengguna_dengan_peran_mahasiswa(): void
    {
        $this->postJson('/api/auth/register', [
            'name' => 'Wendy Virtus',
            'email' => 'wendy@example.com',
            'password' => 'Rahasia123',
            'password_confirmation' => 'Rahasia123',
        ])->assertStatus(201);

        $this->assertDatabaseHas('users', [
            'email' => 'wendy@example.com',
            'peran' => 'mahasiswa',
        ]);
    }

    public function test_profil_memerlukan_token(): void
    {
        $this->getJson('/api/auth/profil')->assertStatus(401);

        $pengguna = User::factory()->create(['email' => 'uji@example.com']);
        Sanctum::actingAs($pengguna, ['mahasiswa:baca']);

        $this->getJson('/api/auth/profil')
            ->assertStatus(200)
            ->assertJsonPath('data.email', 'uji@example.com');
    }
}