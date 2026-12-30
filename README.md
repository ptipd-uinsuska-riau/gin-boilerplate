# Gin Boilerplate

A clean, well-structured Go Gin boilerplate with authentication, user management, and essential features for building REST APIs.

## 🚀 Features

- **Clean Architecture**: Organized with separation of concerns
- **Authentication & Authorization**: JWT-based authentication system
- **Login SSO SDM**: `go-ssot-auth` terpasang, bawaan mati (lihat [Login SSO SDM](#-login-sso-sdm))
- **User Management**: Complete CRUD operations for users
- **Database Integration**: PostgreSQL with GORM ORM
- **Redis Support**: Optional Redis integration for caching
- **Rate Limiting**: Built-in rate limiting middleware
- **Input Sanitization**: XSS and SQL injection protection with configurable sanitization
- **Request Size Limiting**: Protection against DoS attacks through large payloads
- **Error Handling**: Centralized error handling with custom error types
- **Validation**: Request validation using go-playground/validator
- **Logging**: Structured logging with Logrus
- **Configuration**: Environment-based configuration with Viper
- **API Documentation**: Swagger/OpenAPI documentation
- **Graceful Shutdown**: Proper server shutdown handling
- **CORS Support**: Cross-Origin Resource Sharing configuration
- **Health Checks**: Health check endpoints for monitoring

## 📁 Project Structure

```
gin-boilerplate/
├── boot/                   # Dependency injection and setup
├── config/                 # Configuration files
├── docs/                   # API documentation
├── infrastructure/         # Infrastructure layer
│   ├── config/            # Configuration management
│   ├── database/          # Database connection
│   ├── errors/            # Error handling
│   ├── httplib/           # HTTP utilities
│   ├── jwt/               # JWT authentication
│   ├── log/               # Logging
│   ├── middleware/        # Middleware components (auth, rate limiting, security)
│   ├── redis/             # Redis client
│   ├── sanitizer/         # Input sanitization utilities
│   └── validator/         # Request validation
├── modules/               # Business logic modules
│   ├── auth/              # Authentication module
│   ├── health/            # Health check module
│   ├── primitive/         # Common types and structures
│   └── user/              # User management module
├── router/                # Route definitions
├── utils/                 # Utility functions
├── main.go               # Application entry point
├── Makefile              # Build and development commands
└── go.mod                # Go module dependencies
```

## 🛠️ Prerequisites

- Go 1.23 or higher
- PostgreSQL 12 or higher
- Redis (optional)

## 🚀 Quick Start

### 1. Clone the repository

```bash
git clone <repository-url>
cd gin-boilerplate
```

### 2. Install dependencies

```bash
make deps
```

### 3. Setup database

Create a PostgreSQL database:

```sql
CREATE DATABASE gin_boilerplate;
```

### 4. Configure environment

Copy and modify the configuration file:

```bash
cp config.local.yaml config.local.yaml
```

Update the database configuration in `config.local.yaml`:

```yaml
postgres:
  host: "localhost"
  port: 5432
  user: "your_username"
  password: "your_password"
  dbname: "gin_boilerplate"
  sslmode: "disable"
  timezone: "UTC"
```

### 5. Run the application

```bash
make run
```

The server will start on `http://localhost:8080`

## 📚 API Documentation

Once the server is running, you can access the Swagger documentation at:
`http://localhost:8080/swagger/index.html`

## 🔧 Available Commands

```bash
# Build the application
make build

# Run the application
make run

# Run tests
make test

# Run tests with coverage
make test-coverage

# Format code
make fmt

# Lint code
make lint

# Generate swagger docs
make swagger

# Clean build files
make clean

# Install dependencies
make deps
```

## 🌍 Environment Configuration

The application supports multiple environments:

- `local` - Local development (default)
- `dev` - Development environment
- `uat` - User Acceptance Testing
- `prod` - Production environment

Run with specific environment:

```bash
go run main.go -env=dev
```

## 🔐 Authentication

**Kunci JWT.** Isi lewat `GIN_BOILERPLATE_SECRETKEY` (mis. `openssl rand -base64 48`) atau `secretKey` di config. Di luar env local, boot gagal bila kuncinya masih nilai bawaan/contoh atau kurang dari 32 karakter, termasuk saat SSO aktif. Env local berarti flag `-env=local` (bawaan) dan kunci `env` kosong atau `local`; jalankan server dengan `-env=prod`. Ejaan lama `GIN_BOILERPLATE_SECRET_KEY` masih diterima dengan peringatan.

The API uses JWT (JSON Web Tokens) for authentication. Include the token in the Authorization header:

```
Authorization: Bearer <your-jwt-token>
```

### Authentication Endpoints

> Hanya ada bila SSO mati (lihat [Login SSO SDM](#-login-sso-sdm)).

- `POST /api/v1/auth/register` - Register a new user
- `POST /api/v1/auth/login` - Login user
- `GET /api/v1/auth/profile` - Get user profile (requires auth)
- `PUT /api/v1/auth/profile` - Update user profile (requires auth)
- `POST /api/v1/auth/change-password` - Change password (requires auth)

## 🏛️ Login SSO SDM

Login memakai akun SDM UIN Suska Riau lewat [`go-ssot-auth`](https://github.com/ptipd-uinsuska-riau/go-ssot-auth). Bawaannya **mati**: rute SSO baru terdaftar bila `ssot.enabled` bernilai true.

> **Saat `ssot.enabled` bernilai true, login lokal boilerplate mati**: seluruh rute `/api/v1/auth` (termasuk `/auth/register`) dan `/api/v1/users` tidak didaftarkan (404). Kodenya (`modules/auth`, `modules/user`) boleh dibuang dari aplikasi ber-SSO.

### 1. Daftarkan aplikasi di SDM

Dikerjakan oleh pemegang hak kelola di portal SDM (`https://sdm.uin-suska.ac.id`):

1. **Pengaturan → Aplikasi** (`/settings/applications`) → *Tambah Aplikasi*:
   - **App ID**, mis. `CONTOH-APP`. Nilai yang sama dipakai BE (`ssot.appId`) dan FE.
   - **Nama Aplikasi**.
   - **App URL**: origin FE produksi, mis. `https://contoh.uin-suska.ac.id`. SDM mengembalikan pengguna ke `<App URL>/auth/callback`.
   - **Mode Sesi** dan **Maks Sesi Aktif**. `single` berarti login baru mencabut sesi lama.
2. **RBAC** (`/rbac/permissions`, `/rbac/roles`, `/rbac/assignments`): buat kode izin aplikasi (contoh di boilerplate: `contohapp.data-lihat`), masukkan ke role, lalu tugaskan ke pegawai.

   **Kode izin SDM berlaku global, bukan per aplikasi.** Selalu beri awalan nama aplikasi: kode yang sama di dua aplikasi membuat pemegang izin di aplikasi satu lolos di aplikasi lainnya.
3. Kunci JWT SDM (`secretKey`) **tidak diperlukan**. Minta kepada admin SDM hanya bila memakai `verifyMode: local`.

### 2. Env backend

| Env | Wajib | Isi |
|---|---|---|
| `GIN_BOILERPLATE_SSOT_ENABLED` | ya | `true` |
| `GIN_BOILERPLATE_SSOT_BASEURL` | ya | `https://be-sdm.uin-suska.ac.id` (wajib https; http hanya untuk loopback) |
| `GIN_BOILERPLATE_SSOT_APPID` | ya | App ID terdaftar |
| `GIN_BOILERPLATE_SSOT_VERIFYMODE` | tidak | `sdm` (bawaan), `remote`, atau `local` |
| `GIN_BOILERPLATE_SSOT_SECRETKEY` | hanya `local` | kunci JWT SDM; **bukan** `secretKey` aplikasi ini. Diabaikan pada `sdm` |
| `GIN_BOILERPLATE_SSOT_ALLOWEDAUDIENCES` | tidak | dipisah koma; kosong = App ID |

Konfigurasi yang kurang atau salah membuat aplikasi **gagal boot**. Awalan `GIN_BOILERPLATE` diganti lewat konstanta `envPrefix` di `infrastructure/config/secret.go` saat proyek dinamai ulang.

- `sdm` (bawaan): tanda tangan, kedaluwarsa, dan pencabutan sesi dinilai SDM lewat `GET /v1/auth/validate-token` (hasil di-cache 60 detik). Aplikasi tidak memegang kunci SDM. SDM menolak = 401, SDM tak terjangkau = 503.
- `remote`: tanda tangan diperiksa di aplikasi (EdDSA lewat JWKS; HS256 hanya bila `secretKey` diisi), lalu token juga ditanyakan ke SDM. Bila `secretKey` diisi, nilainya wajib kunci asli SDM: nilai lain menolak semua token HS256 (`AUTH_TOKEN_INVALID_SIGNATURE`).
- `local`: tanda tangan diperiksa di aplikasi. Token yang dicabut tetap diterima di rute tanpa cek izin sampai kedaluwarsa.
- Cek izin selalu memanggil SDM dan di-cache 60 detik.
- Jangan memakai `RequireRole`/`CheckRole` pustaka: SDM tidak mengirim `has_role`, jadi selalu menolak. Pakai izin.

### 3. Melindungi rute

Contoh ada di `modules/ssodemo`: `GET /api/v1/sso/me` (cukup login) dan `GET /api/v1/sso/contoh` (perlu izin `contohapp.data-lihat`).

```go
if hr.Setup.SSO != nil { // nil = SSO mati, rute tidak didaftarkan
    group := v1.Group("/laporan")
    group.Use(hr.Setup.SSO.AuthMiddleware())
    group.GET("", hr.Setup.SSO.RequirePermission("contohapp.laporan-lihat"), handler)
}
```

Di handler: `ssotauth.GetUserID(c)` (id_sdm), `GetUserNIP`, `GetUserEmail`, `GetUserUnitID`. Galat dari penjaga berbentuk `{"status":0,"error_code":"…","error_msg":"…"}`.

### 4. Login dari FE

Arahkan peramban ke halaman login SDM:

```
# Produksi: SDM kembali ke <App URL>/auth/callback
https://be-sdm.uin-suska.ac.id/authKJNPFj4389h3gniujs/login?callback=CONTOH-APP

# FE lokal: callback loopback literal + app_id + device_id
https://be-sdm.uin-suska.ac.id/authKJNPFj4389h3gniujs/login?callback=http://127.0.0.1:3000&app_id=CONTOH-APP&device_id=<uuid>
```

Untuk lokal, host **harus** `127.0.0.1`; SDM produksi menolak `localhost`, dan FE juga harus dibuka lewat `http://127.0.0.1:3000`. Tanpa `app_id`, atau bila `app_id` salah ketik / belum terdaftar, token terbit dengan `aud` = `SDM-APP` dan BE menolaknya (`AUTH_TOKEN_AUDIENCE`).

`app_id` wajib berpasangan dengan `device_id`: UUID acak yang dibuat sekali lalu disimpan (mis. `crypto.randomUUID()` di `localStorage`). Tanpanya SDM memakai sidik NIP + peramban, sehingga login di FE lokal mencabut sesi web produksi Anda untuk aplikasi yang sama, dan sebaliknya.

**Git Bash di Windows** mengubah env yang diawali `/` menjadi jalur berkas: `NUXT_PUBLIC_SSO_LOGIN_PATH=/authKJNPFj4389h3gniujs/login` sampai ke FE sebagai `C:/Program Files/Git/authKJNPFj4389h3gniujs/login`. Setel `MSYS_NO_PATHCONV=1`, pakai PowerShell, atau tulis nilainya di berkas `.env`.

SDM lalu memanggil `/auth/callback?token=…&refresh_token=…&user=…`. Halaman itu harus segera membuang query dari riwayat:

```js
// /auth/callback
const q = new URLSearchParams(window.location.search)
window.history.replaceState(null, '', window.location.pathname)
const token = q.get('token')
if (token) sessionStorage.setItem('token', token)

// panggilan API berikutnya
fetch('http://127.0.0.1:8080/api/v1/sso/me', { headers: { Authorization: `Bearer ${sessionStorage.getItem('token')}` } })
```

### 5. Mode palsu (tanpa SDM, hanya env local)

Di `config.local.yaml`: `env: "local"`, `ssot.enabled: true`, dan `ssot.palsu: true`. Token `palsu:<uuid id_sdm>` diterima dengan **semua** izin:

```bash
curl -H "Authorization: Bearer palsu:01987e74-ada6-7891-a0dd-296ae3bd22d1" http://127.0.0.1:8080/api/v1/sso/contoh
```

Boot gagal, sekalipun SSO mati, bila `ssot.palsu: true` sementara flag `-env` bukan `local` **atau** kunci `env` (config atau `GIN_BOILERPLATE_ENV`) bukan `local`. Mode ini juga hanya melayani permintaan langsung dari localhost: dari alamat lain, atau lewat reverse proxy yang mengirim `X-Forwarded-For`/`X-Real-IP`, dijawab 403. Proxy di mesin yang sama tanpa header itu tidak terdeteksi.

### 6. Uji handler

`infrastructure/sso/ssotest` memberi penjaga tiruan dengan izin per pengguna (untuk menguji jalur SDM sungguhan, pakai server SDM palsu dari paket `go-ssot-auth/ssottest`, contoh di `infrastructure/sso/sso_test.go`):

```go
guard := ssotest.New(map[string][]string{"id-berizin": {"contohapp.laporan-lihat"}})
req.Header.Set("Authorization", ssotest.Token("id-berizin"))
```

## 👥 User Management

> Rute di bagian ini dan `/api/v1/auth` hanya ada bila SSO mati.

### User Endpoints

- `GET /api/v1/users` - Get all users (requires auth)
- `GET /api/v1/users/:id` - Get user by ID (requires auth)
- `POST /api/v1/users` - Create new user (requires auth)
- `PUT /api/v1/users/:id` - Update user (requires auth)
- `DELETE /api/v1/users/:id` - Delete user (requires auth)

## 🏥 Health Checks

- `GET /api/v1/health/ping` - Simple ping endpoint
- `GET /api/v1/health/check` - Comprehensive health check

## 🔒 Security Features

### Input Sanitization

The application includes comprehensive input sanitization to protect against XSS and SQL injection attacks:

- **XSS Protection**: Automatically detects and sanitizes script tags, event handlers, and dangerous HTML
- **SQL Injection Protection**: Detects common SQL injection patterns and blocks malicious requests
- **HTML Sanitization**: Removes or escapes dangerous HTML tags and characters
- **Configurable**: Can be enabled/disabled per environment with strict or lenient modes

### Request Size Limiting

Protection against DoS attacks through request size limitations:

- **Body Size Limiting**: Configurable maximum request body size
- **Form Field Limiting**: Limits number of form fields and files
- **Header Size Limiting**: Prevents oversized headers
- **URL Length Limiting**: Restricts maximum URL length
- **Query Parameter Limiting**: Limits number of query parameters

### Configuration

Security features can be configured in your `config.yaml`:

```yaml
security:
  # Input Sanitization
  enableSanitization: true
  enableXSSDetection: true
  enableSQLInjectionDetection: true
  maxStringLength: 1000
  strictMode: true

  # Request Size Limiting
  maxBodySize: 10485760 # 10MB
  maxFormFields: 100
  maxFormMemory: 33554432 # 32MB
  maxFormFiles: 10
  maxHeaderSize: 1048576 # 1MB
  maxURLLength: 2048
  maxQueryParams: 50
  maxFileSize: 52428800 # 50MB
  maxResponseSize: 104857600 # 100MB
```

### Environment-Specific Security

- **Production**: More restrictive limits for enhanced security
- **Development**: Balanced settings for development workflow
- **Testing**: Relaxed settings to facilitate testing

## 🔧 Configuration Options

Key configuration options in `config.yaml`:

```yaml
# Server configuration
port: 8080
logLevel: "DEBUG"
logMode: true
logFormat: "text"

# Database configuration
postgres:
  host: "localhost"
  port: 5432
  user: "postgres"
  password: "password"
  dbname: "gin_boilerplate"
  sslmode: "disable"
  timezone: "UTC"

# Redis configuration (optional)
redis:
  enableRedis: false
  host: "localhost"
  port: 6379
  password: ""
  db: 0

# Rate limiting
rate: 100
interval: "1m"

# JWT configuration (env: GIN_BOILERPLATE_SECRETKEY)
secretKey: ""  # di luar env local wajib acak, minimal 32 karakter
accessTokenExpiry: 24
accessTokenExpiryUnit: "hour"

# Security configuration
security:
  enableSanitization: true
  enableXSSDetection: true
  enableSQLInjectionDetection: true
  maxStringLength: 1000
  strictMode: true
  maxBodySize: 10485760 # 10MB
  maxFormFields: 100
  maxFormMemory: 33554432 # 32MB
  maxFormFiles: 10
  maxHeaderSize: 1048576 # 1MB
  maxURLLength: 2048
  maxQueryParams: 50
  maxFileSize: 52428800 # 50MB
  maxResponseSize: 104857600 # 100MB
```

## 🧪 Testing

Run tests:

```bash
make test
```

Run tests with coverage:

```bash
make test-coverage
```

### Security Testing

Test security features with sample requests:

```bash
# Test XSS protection
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"name": "<script>alert(\"xss\")</script>", "email": "test@example.com", "password": "password123"}'

# Test SQL injection protection
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email": "admin@example.com\"; DROP TABLE users; --", "password": "password"}'

# Test request size limiting
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{"name": "'$(python -c "print('A' * 2000)")'", "email": "test@example.com"}'
```

## 🚀 Deployment

### Docker (Coming Soon)

### Production Configuration

For production deployment:

1. Set environment variables for sensitive data
2. Use `config.prod.yaml` configuration
3. Enable Redis for better performance
4. Configure proper CORS settings
5. Set up proper logging and monitoring

## 🤝 Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📝 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- [Gin Web Framework](https://github.com/gin-gonic/gin)
- [GORM](https://gorm.io/)
- [Logrus](https://github.com/sirupsen/logrus)
- [Viper](https://github.com/spf13/viper)
- [JWT-Go](https://github.com/golang-jwt/jwt)
