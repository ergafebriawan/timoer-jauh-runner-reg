Write-Host "Building Backend API..."
go build -o main.exe .
Write-Host "Backend API Build Successful: main.exe created."

Write-Host "Building Migrate Tool..."
go build -o migrate.exe ./cmd/migrate/main.go
Write-Host "Migrate Tool Build Successful: migrate.exe created."

Write-Host "Building Seed Tool..."
go build -o seed.exe ./cmd/seed/main.go
Write-Host "Seed Tool Build Successful: seed.exe created."

Write-Host "`n[CARA PENGGUNAAN]:"
Write-Host "1. Pastikan PostgreSQL berjalan dan database 'timoerjauh' sudah ada."
Write-Host "2. Jalankan .\migrate.exe untuk membuat tabel."
Write-Host "3. Jalankan .\seed.exe untuk mengisi data tiruan."
Write-Host "4. Jalankan .\main.exe untuk menghidupkan server API."
