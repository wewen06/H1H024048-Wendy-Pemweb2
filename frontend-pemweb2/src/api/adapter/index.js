import { BACKEND_AKTIF } from '../konfigurasi'
import * as fiber from './fiber'
import * as laravel from './laravel'

const daftarAdapter = { fiber, laravel }

export default daftarAdapter[BACKEND_AKTIF]