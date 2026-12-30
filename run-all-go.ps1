# Dragonball - supervisor: chay 11 service Go trong 1 cua so duy nhat.
#
# Cach chay:
#   1) Build mot lan ra bin\<service>.exe (duong dan CO DINH).
#      go run bien dich sang %TEMP%\go-build<random> moi lan -> Windows
#      Firewall/SmartScreen coi la file moi va hoi "Allow" lai moi lan.
#      Build ra bin\ thi chi hoi mot lan, lan sau chay im lang.
#   2) Chay exe truc tiep (KHONG qua PowerShell con) voi
#      Start-Process -RedirectStandardOutput/-Error -> khong mo cua so moi.
#      Moi service chay trong thu muc cua no de doc dung .env.
#      Log: logs\<service>.log va logs\<service>.err.log (ghi de moi lan).
# Ctrl+C: PowerShell dung script va finally -> kill TAT CA service.
# Yeu cau: Postgres (5432) + Redis (6379) dang chay.
param(
    # Chi dung de test: thoat sau N giay (break khoi vong doi, van chay finally).
    [int]$RunForSeconds = 0
)

$ErrorActionPreference = 'Stop'
$Root = $PSScriptRoot
$Backend = Join-Path $Root 'backend'
$LogDir = Join-Path $Root 'logs'
$BinDir = Join-Path $Root 'bin'
New-Item -ItemType Directory -Force -Path $LogDir, $BinDir | Out-Null

# --- Tim Go ---
$goExe = $null
$goInPath = Get-Command go -ErrorAction SilentlyContinue
if ($goInPath) { $goExe = $goInPath.Source }
elseif (Test-Path 'C:\Program Files\Go\bin\go.exe') { $goExe = 'C:\Program Files\Go\bin\go.exe' }
if (-not $goExe) {
    Write-Host '[LOI] Khong tim thay Go. Cai Go 1.25+ tu https://go.dev/dl/ roi chay lai.' -ForegroundColor Red
    exit 1
}

# --- Kiem tra Postgres + Redis dang nghe (netstat, khong dung Test-NetConnection de tranh treo) ---
if (-not ((netstat -ano -p tcp | Select-String ':5432\s').Line -match 'LISTENING')) {
    Write-Host '[CANH BAO] Postgres :5432 chua nghe - service PG se fail.' -ForegroundColor Yellow
}
if (-not ((netstat -ano -p tcp | Select-String ':6379\s').Line -match 'LISTENING')) {
    Write-Host '[CANH BAO] Redis :6379 chua nghe - service Redis se fail.' -ForegroundColor Yellow
}

# --- Kiem tra .env ---
$services = @(
    'dragonboy-disciple-service-go'
    'dragonboy-item-service-go'
    'dragonboy-pay-service-go'
    'dragonboy-game-data-service-go'
    'dragonboy-social-network-service-go'
    'dragonboy-admin-service-go'
    'dragonboy-auth-service-go'
    'dragonboy-user-service-go'
    'dragonboy-queue-service-go'
    'dragonboy-game-service-go'
    'dragonboy-api-gateway-go'
)
$missing = @($services | Where-Object { -not (Test-Path (Join-Path $Backend "$_\.env")) })
if ($missing) {
    Write-Host "[LOI] Thieu .env cho: $($missing -join ' ')" -ForegroundColor Red
    Write-Host '      Tao bang: copy .env.example .env trong tung thu muc, dien PG_PASSWORD.'
    exit 1
}

# --- Khong chay trung: cong 50051 (auth) dang nghe thi da co bot chay ---
if ((netstat -ano -p tcp | Select-String ':50051\s').Line -match 'LISTENING') {
    Write-Host '[LOI] Co service dang chay roi (cong 50051 dang nghe).' -ForegroundColor Red
    Write-Host '      Ctrl+C trong cua so dang chay, hoac: taskkill /IM dragonboy-*.exe /F'
    exit 1
}

function Get-DescendantIds([int]$ParentId) {
    $ids = @()
    $children = Get-CimInstance Win32_Process -Filter "ParentProcessId = $ParentId" -ErrorAction SilentlyContinue
    foreach ($c in $children) {
        $ids += $c.ProcessId
        $ids += Get-DescendantIds $c.ProcessId
    }
    return $ids
}

$procs = @()
try {
    Write-Host "Go: $goExe"
    & $goExe version

    # --- 1) Build 11 service ra bin\ (duong dan co dinh) ---
    Write-Host ''
    Write-Host '=== Build 11 service (lan dau lam cham, lan sau dung cache) ==='
    foreach ($svc in $services) {
        $exe = Join-Path $BinDir "$svc.exe"
        Write-Host "[build] $svc ..."
        Push-Location (Join-Path $Backend $svc)
        try {
            & $goExe build -o $exe ./cmd/api
            if ($LASTEXITCODE -ne 0) { throw "go build that bai (exit $LASTEXITCODE)" }
        } catch {
            Write-Host "[FAIL build] $svc : $_" -ForegroundColor Red
            Pop-Location
            continue
        }
        Pop-Location
    }
    $missingExe = @($services | Where-Object { -not (Test-Path (Join-Path $BinDir "$_.exe")) })
    if ($missingExe) {
        Write-Host "[LOI] Build that bai cho: $($missingExe -join ' ')" -ForegroundColor Red
        exit 1
    }
    Write-Host 'Build xong 11/11.'

    # --- 2) Chay exe truc tiep, an, redirect log (khong mo cua so moi) ---
    Write-Host ''
    Write-Host '=== Khoi dong 11 service (1 cua so duy nhat) ==='
    $i = 0
    foreach ($svc in $services) {
        $i++
        $exe = Join-Path $BinDir "$svc.exe"
        Write-Host ("[{0}/11] Khoi dong {1} ..." -f $i, $svc)
        $p = Start-Process -FilePath $exe `
            -WorkingDirectory (Join-Path $Backend $svc) `
            -WindowStyle Hidden -PassThru `
            -RedirectStandardOutput (Join-Path $LogDir "$svc.log") `
            -RedirectStandardError (Join-Path $LogDir "$svc.err.log")
        $procs += [pscustomobject]@{ Name = $svc; Proc = $p }
        # Nghi 2 giay giua cac service de PG/Redis kip san sang.
        Start-Sleep -Seconds 2
    }

    Write-Host ''
    Write-Host 'Da khoi dong 11 service trong cua so nay.'
    Write-Host '  Gateway health: http://localhost:3000/health'
    Write-Host "  Log: $LogDir\<service>.log (+ .err.log)"
    Write-Host '  Ctrl+C de DUNG TAT CA service.'
    Write-Host ''
    Write-Host 'Cho cac service san sang (10s)...'
    Start-Sleep -Seconds 10

    $healthPorts = 3000, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3011, 3012
    $ok = 0; $fail = 0
    foreach ($port in $healthPorts) {
        try {
            $null = Invoke-WebRequest -Uri "http://localhost:$port/health" -TimeoutSec 3 -UseBasicParsing
            $ok++; Write-Host "  [OK]   healthcheck :$port"
        } catch {
            $fail++; Write-Host "  [FAIL] healthcheck :$port" -ForegroundColor Red
        }
    }
    Write-Host ''
    Write-Host "Tong: $ok OK / $fail FAIL"
    if ($fail -gt 0) { Write-Host "Xem log: $LogDir (service fail thuong loi .env hoac cong bi chiem)." -ForegroundColor Yellow }
    Write-Host ''
    Write-Host 'Kiem tra xong. Ctrl+C de dung tat ca service.'
    Write-Host ''

    # --- Doi Ctrl+C. Ctrl+C dung script va finally duoi day chay. ---
    $startedAt = Get-Date
    while ($true) {
        foreach ($entry in $procs) {
            if ($entry.Proc -and $entry.Proc.HasExited) {
                Write-Host "[!!] $($entry.Name) da thoat (exit $($entry.Proc.ExitCode)) - xem $LogDir\$($entry.Name).log" -ForegroundColor Yellow
                $entry.Proc = $null
            }
        }
        if ($RunForSeconds -gt 0 -and ((Get-Date) - $startedAt).TotalSeconds -ge $RunForSeconds) {
            break
        }
        Start-Sleep -Seconds 1
    }
}
finally {
    # --- Dung tat ca: kill cay process cua tung service ---
    if ($procs.Count -gt 0) {
        Write-Host 'Dang dung tat ca service...'
        foreach ($entry in $procs) {
            if ($entry.Proc -and -not $entry.Proc.HasExited) {
                foreach ($descId in Get-DescendantIds $entry.Proc.Id) {
                    Stop-Process -Id $descId -Force -ErrorAction SilentlyContinue
                }
                Stop-Process -Id $entry.Proc.Id -Force -ErrorAction SilentlyContinue
            }
        }
        Write-Host 'Da dung tat ca service.'
    }
}
